// Paquete servidor: el RPG como servicio web que recibe y responde JSON.
//
// Semana 7: servicios web y concurrencia.
//
// Las reglas siguen en los paquetes grupo, tienda y combate, que no saben
// nada de HTTP. Este paquete solo traduce: lee la solicitud, llama a las
// reglas y responde con JSON y un código de estado. Es la misma separación
// que hacía el menú de la consola (paquete main).
//
// Servicios (Go 1.22+: el patrón lleva el método y comodines como {n}):
//
//	GET    /grupo                    200  el grupo completo
//	GET    /grupo/{n}                200  un personaje (1 a 3) · 404
//	PUT    /grupo/{n}/arma           200  equipa un arma del inventario · 400 · 404
//	GET    /tienda                   200  el catálogo
//	POST   /tienda/compras           201  compra un producto · 400 · 404 · 409
//	POST   /tienda/ventas            200  vende un arma guardada · 404
//	POST   /combate                  201  empieza un combate (?enemigo=golem) · 409
//	GET    /combate                  200  el estado del combate · 404
//	POST   /combate/acciones         200  actúa el personaje de turno · 400 · 404
//	DELETE /combate                  204  el grupo huye · 404
//	GET    /simulaciones             200  ?enemigo=golem&n=1000&estrategia=atacar · 400
package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"

	"rpg/combate"
	"rpg/enemigo"
	"rpg/grupo"
	"rpg/partida"
	"rpg/personaje"
	"rpg/simulacion"
	"rpg/tienda"
)

var (
	ErrSinCombate     = errors.New("no hay un combate en curso")
	ErrCombateEnCurso = errors.New("ya hay un combate en curso")
	ErrJSONInvalido   = errors.New("JSON inválido")
	ErrAccionInvalida = errors.New("acción inválida")
)

// Juego es el estado compartido del servidor: una sola partida.
//
// Semana 7: el servidor de net/http atiende CADA solicitud en su propia
// goroutine. Si dos solicitudes llegan a la vez, dos goroutines tocarían el
// mismo grupo al mismo tiempo: una condición de carrera. El Mutex deja pasar
// a una sola a la vez; las demás esperan en Lock() hasta que la primera
// llame a Unlock(). Todos los handlers que leen o cambian el estado lo usan.
type Juego struct {
	mu      sync.Mutex
	grupo   *grupo.Grupo
	tienda  *tienda.Tienda
	combate *combate.Combate
	turnos  []*personaje.Personaje // quiénes faltan por actuar en esta ronda
	rng     *rand.Rand             // tampoco es seguro entre goroutines: lo protege mu
	semilla uint64
}

// New crea una partida nueva con esas monedas.
func New(monedas int, semilla uint64) (*Juego, error) {
	g, err := partida.NuevoGrupo(monedas)
	if err != nil {
		return nil, err
	}
	t, err := tienda.New()
	if err != nil {
		return nil, err
	}
	return &Juego{grupo: g, tienda: t, rng: rand.New(rand.NewPCG(semilla, 0)), semilla: semilla}, nil
}

// Rutas registra cada servicio en un enrutador (ServeMux).
// Una ruta con método («GET /tienda») responde 405 a los demás métodos, y
// una ruta que no existe responde 404, sin escribir nada más.
func (j *Juego) Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /grupo", j.verGrupo)
	mux.HandleFunc("GET /grupo/{n}", j.verPersonaje)
	mux.HandleFunc("PUT /grupo/{n}/arma", j.equipar)
	mux.HandleFunc("GET /tienda", j.verTienda)
	mux.HandleFunc("POST /tienda/compras", j.comprar)
	mux.HandleFunc("POST /tienda/ventas", j.vender)
	mux.HandleFunc("POST /combate", j.empezarCombate)
	mux.HandleFunc("GET /combate", j.verCombate)
	mux.HandleFunc("POST /combate/acciones", j.actuar)
	mux.HandleFunc("DELETE /combate", j.huir)
	mux.HandleFunc("GET /simulaciones", j.simular)
	return mux
}

// leerJSON decodifica el cuerpo de la solicitud en v.
// Si el JSON está mal escrito o un tipo no coincide (texto donde va un
// número), Decode devuelve error y el servicio responde 400.
func leerJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("%w: %v", ErrJSONInvalido, err)
	}
	return nil
}

// numeroDeRuta lee el comodín {n} de la ruta: /grupo/2 → 2.
func numeroDeRuta(r *http.Request) (int, error) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		return 0, fmt.Errorf("%q no es un número: %w", r.PathValue("n"), ErrJSONInvalido)
	}
	return n, nil
}

// --- Grupo ---

func (j *Juego) verGrupo(w http.ResponseWriter, r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock() // defer: se libera aunque haya un return antes
	responderJSON(w, http.StatusOK, grupoJSON(j.grupo))
}

func (j *Juego) verPersonaje(w http.ResponseWriter, r *http.Request) {
	n, err := numeroDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	p, err := j.grupo.Miembro(n - 1)
	if err != nil {
		responderError(w, err) // grupo.ErrIndiceInvalido → 404
		return
	}
	responderJSON(w, http.StatusOK, personajeJSON(n-1, p))
}

// equipar: PUT /grupo/2/arma con {"inventario": 1}.
// PUT porque reemplaza el arma del personaje.
func (j *Juego) equipar(w http.ResponseWriter, r *http.Request) {
	n, err := numeroDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var pedido pedidoVenta
	if err := leerJSON(r, &pedido); err != nil {
		responderError(w, err)
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	p, err := j.grupo.Miembro(n - 1)
	if err != nil {
		responderError(w, err)
		return
	}
	inventario := j.grupo.Inventario()
	k := pedido.Inventario - 1
	if k < 0 || k >= len(inventario) {
		responderError(w, fmt.Errorf("arma %d: %w", pedido.Inventario, grupo.ErrIndiceInvalido))
		return
	}
	anterior, err := p.Equipar(inventario[k])
	if err != nil {
		responderError(w, err) // personaje.ErrArmaIncompatible → 400
		return
	}
	if _, err := j.grupo.SacarArma(k); err != nil {
		responderError(w, err)
		return
	}
	j.grupo.AgregarArma(anterior)
	responderJSON(w, http.StatusOK, personajeJSON(n-1, p))
}

// --- Tienda ---

func (j *Juego) verTienda(w http.ResponseWriter, r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	catalogo := []ArticuloJSON{}
	for i, a := range j.tienda.Catalogo() {
		catalogo = append(catalogo, articuloJSON(i, a))
	}
	responderJSON(w, http.StatusOK, catalogo)
}

// comprar: POST /tienda/compras con {"producto": 8}.
// POST porque crea algo nuevo (una compra) y responde 201 Created.
func (j *Juego) comprar(w http.ResponseWriter, r *http.Request) {
	var pedido pedidoCompra
	if err := leerJSON(r, &pedido); err != nil {
		responderError(w, err)
		return
	}

	// Sin este Lock, dos compras simultáneas podrían leer las mismas monedas,
	// pagar las dos con el mismo dinero y perder una poción al hacer append.
	// Lo demuestra TestComprasSimultaneas.
	j.mu.Lock()
	defer j.mu.Unlock()
	art, err := j.tienda.Comprar(j.grupo, pedido.Producto-1)
	if err != nil {
		responderError(w, err) // 404 si no existe, 409 si no alcanzan las monedas
		return
	}
	responderJSON(w, http.StatusCreated, map[string]any{
		"compraste": articuloJSON(pedido.Producto-1, art),
		"monedas":   j.grupo.Monedas(),
	})
}

func (j *Juego) vender(w http.ResponseWriter, r *http.Request) {
	var pedido pedidoVenta
	if err := leerJSON(r, &pedido); err != nil {
		responderError(w, err)
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	a, pago, err := j.tienda.Vender(j.grupo, pedido.Inventario-1)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"vendiste": articuloJSON(pedido.Inventario-1, a),
		"pago":     pago,
		"monedas":  j.grupo.Monedas(),
	})
}

// --- Combate ---

// empezarCombate: POST /combate o POST /combate?enemigo=golem.
// El parámetro de la URL (query string) se lee con r.URL.Query().Get.
func (j *Juego) empezarCombate(w http.ResponseWriter, r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.combate != nil {
		responderError(w, ErrCombateEnCurso)
		return
	}
	var c *combate.Combate
	var err error
	if clave := r.URL.Query().Get("enemigo"); clave != "" {
		var t enemigo.Tipo
		t, err = simulacion.BuscarEnemigo(clave)
		if err == nil {
			c, err = combate.NewContra(j.grupo, j.rng, t)
		}
	} else {
		c, err = combate.New(j.grupo, j.rng)
	}
	if err != nil {
		responderError(w, err)
		return
	}
	j.combate = c
	j.nuevaRonda()
	responderJSON(w, http.StatusCreated, combateJSON(c, j.grupo, j.turnos[0]))
}

func (j *Juego) verCombate(w http.ResponseWriter, r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.combate == nil {
		responderError(w, ErrSinCombate)
		return
	}
	responderJSON(w, http.StatusOK, combateJSON(j.combate, j.grupo, j.turnos[0]))
}

// actuar: POST /combate/acciones con, por ejemplo,
// {"accion": "magia", "hechizo": 2, "objetivo": 1}.
// Actúa el personaje de turno. Cuando ya actuaron todos, atacan los enemigos.
func (j *Juego) actuar(w http.ResponseWriter, r *http.Request) {
	var pedido pedidoAccion
	if err := leerJSON(r, &pedido); err != nil {
		responderError(w, err)
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.combate == nil {
		responderError(w, ErrSinCombate)
		return
	}
	c, p := j.combate, j.turnos[0]

	var texto string
	var err error
	switch pedido.Accion {
	case "atacar":
		texto, err = c.Atacar(p, pedido.Objetivo-1)
	case "magia":
		texto, err = c.LanzarHechizo(p, pedido.Hechizo-1, pedido.Objetivo-1)
	case "objeto":
		texto, err = c.UsarObjeto(p, pedido.Objeto-1, pedido.Objetivo-1)
	case "defender":
		texto = c.Defender(p)
	case "auto": // la estrategia del simulador decide por el jugador
		texto = p.Nombre() + " actúa en automático."
		err = simulacion.Actuar(c, j.grupo, p)
	default:
		err = fmt.Errorf("%q (usa atacar, magia, objeto, defender o auto): %w", pedido.Accion, ErrAccionInvalida)
	}
	if err != nil {
		responderError(w, err) // 400, y el turno sigue siendo del mismo personaje
		return
	}

	res := ResultadoAccion{Registro: []string{texto}}
	j.turnos = j.turnos[1:]
	if fin, _ := c.Terminado(); !fin && len(j.turnos) == 0 {
		res.Registro = append(res.Registro, c.TurnoEnemigos()...)
		if fin, _ := c.Terminado(); !fin {
			j.nuevaRonda()
		}
	}
	if fin, victoria := c.Terminado(); fin {
		res.Terminado, res.Victoria = true, victoria
		res.Registro = append(res.Registro, j.terminarCombate(victoria))
	} else {
		res.Combate = combateJSON(c, j.grupo, j.turnos[0])
	}
	res.Monedas = j.grupo.Monedas()
	responderJSON(w, http.StatusOK, res)
}

// huir: DELETE /combate. 204 No Content: salió bien y no hay nada que mostrar.
func (j *Juego) huir(w http.ResponseWriter, r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.combate == nil {
		responderError(w, ErrSinCombate)
		return
	}
	j.combate, j.turnos = nil, nil
	j.grupo.RecuperarTodos()
	w.WriteHeader(http.StatusNoContent)
}

// nuevaRonda empieza la ronda y anota quiénes deben actuar.
// Se llama con mu tomado.
func (j *Juego) nuevaRonda() {
	j.combate.IniciarRonda()
	j.turnos = j.grupo.Vivos()
}

// terminarCombate aplica la recompensa o la pérdida. Se llama con mu tomado.
func (j *Juego) terminarCombate(victoria bool) string {
	defer func() { j.combate, j.turnos = nil, nil }()
	defer j.grupo.RecuperarTodos()
	if victoria {
		oro := j.combate.Recompensa()
		j.grupo.GanarMonedas(oro)
		return fmt.Sprintf("¡Victoria! Ganas %d monedas.", oro)
	}
	perdida := j.grupo.Monedas() / 2
	j.grupo.GastarMonedas(perdida)
	return fmt.Sprintf("Derrota. Pierdes %d monedas.", perdida)
}

// --- Simulaciones ---

// simular: GET /simulaciones?enemigo=golem&n=1000&estrategia=atacar.
// No toma el Mutex: no toca la partida. Cada simulación arma sus propios grupos
// en sus propias goroutines (paquete simulacion).
func (j *Juego) simular(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	t, err := simulacion.BuscarEnemigo(q.Get("enemigo"))
	if err != nil {
		responderError(w, err)
		return
	}
	n := 1000
	if texto := q.Get("n"); texto != "" {
		if n, err = strconv.Atoi(texto); err != nil {
			responderError(w, fmt.Errorf("n=%q: %w", texto, simulacion.ErrCantidadInvalida))
			return
		}
	}
	estrategia := q.Get("estrategia")
	if estrategia == "" {
		estrategia = "auto"
	}
	res, err := simulacion.Simular(t, estrategia, n, 0, j.semilla)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, res)
}
