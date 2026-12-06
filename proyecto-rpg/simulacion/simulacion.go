// Paquete simulacion: juega muchos combates automáticos para medir qué tan
// difícil es cada enemigo.
//
// Semana 7: concurrencia. Cada combate es independiente de los demás, así que
// se pueden jugar a la vez en varias goroutines. El paquete usa las tres
// herramientas de la semana:
//
//   - goroutines (go func) que juegan combates en paralelo,
//   - canales que reparten el trabajo y recogen los resultados,
//   - una sync.WaitGroup que avisa cuándo terminaron todas.
//
// No hay ningún dato compartido que proteger con un Mutex: cada goroutine
// crea su propio grupo y su propio generador de azar, y los resultados viajan
// por un canal hasta una sola goroutine que los suma.
package simulacion

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"

	"rpg/combate"
	"rpg/enemigo"
	"rpg/grupo"
	"rpg/partida"
	"rpg/personaje"
)

// MaxCombates limita una simulación para que nadie bloquee el servidor.
const MaxCombates = 100_000

// maxRondas corta un combate que no termina (no debería pasar).
const maxRondas = 100

var (
	ErrEnemigoDesconocido    = errors.New("enemigo desconocido")
	ErrCantidadInvalida      = errors.New("cantidad de combates inválida")
	ErrEstrategiaDesconocida = errors.New("estrategia desconocida")
)

// claves: el nombre corto de cada enemigo, como se escribe en la URL.
var claves = map[string]enemigo.Tipo{
	"slime":     enemigo.Slime,
	"esqueleto": enemigo.Esqueleto,
	"golem":     enemigo.Golem,
	"espectro":  enemigo.Espectro,
	"lobo":      enemigo.LoboHelado,
}

// BuscarEnemigo traduce «golem» a enemigo.Golem.
func BuscarEnemigo(clave string) (enemigo.Tipo, error) {
	t, ok := claves[clave] // semana 3: «coma ok»
	if !ok {
		return 0, fmt.Errorf("%q (usa slime, esqueleto, golem, espectro o lobo): %w", clave, ErrEnemigoDesconocido)
	}
	return t, nil
}

// Resultado resume una simulación. Las etiquetas eligen el nombre de cada
// clave del JSON (semana 7); sin ellas, la clave sería el nombre del campo.
type Resultado struct {
	Enemigo        string  `json:"enemigo"`
	Combates       int     `json:"combates"`
	Victorias      int     `json:"victorias"`
	Porcentaje     float64 `json:"porcentaje"`
	RondasPromedio float64 `json:"rondasPromedio"`
	VidaRestante   float64 `json:"vidaRestante"` // % de la vida del grupo al ganar
	Estrategia     string  `json:"estrategia"`
	Trabajadores   int     `json:"trabajadores"`
}

// Estrategia decide qué hace un personaje en su turno.
// Semana 2: las funciones son valores; Simular recibe la estrategia como parámetro.
type Estrategia func(c *combate.Combate, g *grupo.Grupo, p *personaje.Personaje) error

// estrategias por nombre, para elegirla desde la URL o la consola.
var estrategias = map[string]Estrategia{
	"auto":   Actuar,
	"atacar": SoloAtacar,
}

// BuscarEstrategia traduce «auto» o «atacar» a la función.
func BuscarEstrategia(nombre string) (Estrategia, error) {
	e, ok := estrategias[nombre]
	if !ok {
		return nil, fmt.Errorf("estrategia %q (usa auto o atacar): %w", nombre, ErrEstrategiaDesconocida)
	}
	return e, nil
}

// combateJugado es lo que cada goroutine manda por el canal de resultados.
type combateJugado struct {
	victoria bool
	rondas   int
	vida     int // vida que le quedó al grupo, sumando los tres
	vidaMax  int // vida máxima del grupo, sumando los tres
	err      error
}

// Simular juega n combates contra tres enemigos del mismo tipo, repartidos
// entre varias goroutines.
//
// El combate número i siempre usa la semilla (semilla, i): por eso el
// resultado es el mismo con 1 goroutine o con 8, aunque el orden en que
// terminan cambie en cada ejecución.
func Simular(tipo enemigo.Tipo, estrategia string, n, trabajadores int, semilla uint64) (Resultado, error) {
	decidir, err := BuscarEstrategia(estrategia)
	if err != nil {
		return Resultado{}, err
	}
	if n < 1 || n > MaxCombates {
		return Resultado{}, fmt.Errorf("%d (de 1 a %d): %w", n, MaxCombates, ErrCantidadInvalida)
	}
	if trabajadores < 1 {
		trabajadores = runtime.NumCPU()
	}
	muestra, err := enemigo.New(tipo)
	if err != nil {
		return Resultado{}, err
	}

	trabajos := make(chan int)                           // sin búfer: cada número espera a un trabajador libre
	resultados := make(chan combateJugado, trabajadores) // con búfer: los trabajadores no esperan al que suma
	var wg sync.WaitGroup

	// 1. Los trabajadores: cada uno recibe números de combate hasta que el
	//    canal se cierre, juega ese combate y manda el resultado.
	for w := 0; w < trabajadores; w++ {
		wg.Add(1) // se suma ANTES de lanzar la goroutine
		go func() {
			defer wg.Done() // avisa que terminó, pase lo que pase
			for i := range trabajos {
				resultados <- jugar(tipo, decidir, semilla, i)
			}
		}()
	}

	// 2. El repartidor: manda los números 0..n-1 y cierra el canal.
	//    Cerrar es lo que hace terminar el for-range de cada trabajador.
	go func() {
		for i := 0; i < n; i++ {
			trabajos <- i
		}
		close(trabajos)
	}()

	// 3. Cuando todos los trabajadores llamaron a Done, nadie más va a
	//    enviar resultados: se cierra el canal para terminar el paso 4.
	go func() {
		wg.Wait()
		close(resultados)
	}()

	// 4. Esta goroutine es la ÚNICA que suma: los contadores no se comparten,
	//    así que no hace falta Mutex. «No comuniques compartiendo memoria;
	//    comparte memoria comunicándote».
	r := Resultado{Enemigo: muestra.Nombre(), Combates: n, Estrategia: estrategia, Trabajadores: trabajadores}
	// Se suman enteros: con float64, el orden de la suma (que depende de qué
	// goroutine termina primero) cambiaría los últimos decimales.
	totalRondas, totalVida, totalMax := 0, 0, 0
	var primerError error
	for c := range resultados {
		if c.err != nil && primerError == nil {
			primerError = c.err
		}
		if c.victoria {
			r.Victorias++
			totalVida += c.vida
			totalMax += c.vidaMax
		}
		totalRondas += c.rondas
	}
	if primerError != nil {
		return Resultado{}, primerError
	}
	r.Porcentaje = 100 * float64(r.Victorias) / float64(n)
	r.RondasPromedio = float64(totalRondas) / float64(n)
	if r.Victorias > 0 {
		r.VidaRestante = 100 * float64(totalVida) / float64(totalMax)
	}
	return r, nil
}

// jugar juega un combate completo con una estrategia automática.
// Cada llamada crea SU grupo y SU generador: rand.Rand no se puede usar
// desde varias goroutines a la vez.
func jugar(tipo enemigo.Tipo, decidir Estrategia, semilla uint64, i int) combateJugado {
	rng := rand.New(rand.NewPCG(semilla, uint64(i)))
	g, err := partida.NuevoGrupo(partida.MonedasIniciales)
	if err != nil {
		return combateJugado{err: err}
	}
	c, err := combate.NewContra(g, rng, tipo, tipo, tipo)
	if err != nil {
		return combateJugado{err: err}
	}
	for c.Ronda() < maxRondas {
		c.IniciarRonda()
		for _, p := range g.Vivos() {
			if fin, _ := c.Terminado(); fin {
				break
			}
			if err := decidir(c, g, p); err != nil {
				return combateJugado{err: err}
			}
		}
		if fin, _ := c.Terminado(); !fin {
			c.TurnoEnemigos()
		}
		if fin, victoria := c.Terminado(); fin {
			vida, vidaMax := vidaDelGrupo(g)
			return combateJugado{victoria: victoria, rondas: c.Ronda(), vida: vida, vidaMax: vidaMax}
		}
	}
	return combateJugado{victoria: false, rondas: c.Ronda()}
}

// Actuar es la estrategia automática de un personaje:
//  1. Si sabe curar, tiene MP y un aliado está bajo la mitad de vida, lo cura.
//  2. Si no, usa contra el primer enemigo vivo lo que más daño espera hacer:
//     el ataque normal o un hechizo de ataque que le alcance.
//
// Es exportada porque también la usa el servicio web para el «modo automático».
func Actuar(c *combate.Combate, g *grupo.Grupo, p *personaje.Personaje) error {
	hechizos := p.Hechizos()

	// 1. Curar.
	for h, hz := range hechizos {
		if hz.Tipo != personaje.Curacion || p.MP() < hz.Costo {
			continue
		}
		herido, minimo := -1, 0.5
		for k, m := range g.Miembros() {
			if !m.EstaVivo() {
				continue
			}
			if frac := float64(m.Vida()) / float64(m.VidaMax()); frac < minimo {
				herido, minimo = k, frac
			}
		}
		if herido >= 0 {
			_, err := c.LanzarHechizo(p, h, herido)
			return err
		}
	}

	// 2. Atacar al primer enemigo vivo con lo que más daño espera.
	objetivo := -1
	for k, e := range c.Enemigos() {
		if e.EstaVivo() {
			objetivo = k
			break
		}
	}
	if objetivo < 0 {
		return nil // ya no quedan enemigos
	}
	e := c.Enemigos()[objetivo]
	mejor := -1 // -1 = ataque normal
	mejorPoder := float64(p.Ataque()) * e.Multiplicador(p.ElementoAtaque())
	for h, hz := range hechizos {
		if hz.Tipo != personaje.Ataque || p.MP() < hz.Costo {
			continue
		}
		if poder := float64(hz.Potencia+p.Magia()) * e.Multiplicador(hz.Elemento); poder > mejorPoder {
			mejor, mejorPoder = h, poder
		}
	}
	var err error
	if mejor < 0 {
		_, err = c.Atacar(p, objetivo)
	} else {
		_, err = c.LanzarHechizo(p, mejor, objetivo)
	}
	return err
}

// SoloAtacar: todos usan el ataque normal contra el primer enemigo vivo.
// Sirve para comparar: ¿cuánto ayuda aprovechar las debilidades?
func SoloAtacar(c *combate.Combate, g *grupo.Grupo, p *personaje.Personaje) error {
	for k, e := range c.Enemigos() {
		if e.EstaVivo() {
			_, err := c.Atacar(p, k)
			return err
		}
	}
	return nil
}

// vidaDelGrupo suma la vida y la vida máxima de los tres.
func vidaDelGrupo(g *grupo.Grupo) (vida, maxima int) {
	for _, m := range g.Miembros() {
		vida += m.Vida()
		maxima += m.VidaMax()
	}
	return vida, maxima
}
