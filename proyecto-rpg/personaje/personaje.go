// Paquete personaje: los miembros del grupo (guerrero, mago blanco, mago negro).
package personaje

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"rpg/atributos"
	"rpg/elemento"
	"rpg/equipo"
)

// Semana 5: errores con nombre. Quien llama los reconoce con errors.Is
// aunque vengan envueltos con más contexto.
var (
	ErrNombreInvalido   = errors.New("nombre inválido")
	ErrMPInsuficiente   = errors.New("MP insuficiente")
	ErrArmaIncompatible = errors.New("arma incompatible con la clase")
)

// Personaje es un miembro del grupo.
//
// Semana 4: incrustación. Al escribir solo el tipo atributos.Atributos, sus
// métodos (Vida, RecibirDano, Curar...) se «promueven»: p.Vida() funciona
// como si Vida fuera de Personaje. Es composición, no herencia.
//
// Semana 6: el campo clase es de tipo interfaz (Clase). Guarda cualquier
// valor que la implemente: Guerrero{}, MagoBlanco{} o MagoNegro{}.
type Personaje struct {
	atributos.Atributos
	nombre   string
	clase    Clase
	mp       int
	mpMax    int
	arma     equipo.Arma
	hechizos []Hechizo
}

// ErrSinClase indica que se intentó crear un personaje sin clase.
var ErrSinClase = errors.New("falta la clase del personaje")

// New crea un personaje de cualquier clase.
// Semana 4: constructor. Semana 2: múltiples retornos (valor, error).
// Semana 6: polimorfismo. New recibe la interfaz Clase y no necesita saber
// cuál es: le pide sus estadísticas y sus hechizos, y cada clase responde
// con los suyos. Antes había un constructor por clase.
func New(nombre string, clase Clase, arma equipo.Arma) (*Personaje, error) {
	// Una variable de tipo interfaz sin valor es nil.
	if clase == nil {
		return nil, fmt.Errorf("personaje %q: %w", nombre, ErrSinClase)
	}
	b := clase.Base()
	attrs, err := atributos.New(b.Vida, b.Ataque, b.Magia, b.Defensa)
	if err != nil {
		return nil, fmt.Errorf("personaje %q: %w", nombre, err)
	}
	p := &Personaje{Atributos: attrs, clase: clase, mp: b.MP, mpMax: b.MP, hechizos: clase.Hechizos()}
	// Semana 5: el constructor reutiliza los setters para no repetir validaciones.
	if err := p.SetNombre(nombre); err != nil {
		return nil, err
	}
	if _, err := p.Equipar(arma); err != nil {
		return nil, err
	}
	return p, nil
}

// --- Getters (semana 5) ---

func (p *Personaje) Nombre() string    { return p.nombre }
func (p *Personaje) Clase() Clase      { return p.clase }
func (p *Personaje) MP() int           { return p.mp }
func (p *Personaje) MPMax() int        { return p.mpMax }
func (p *Personaje) Arma() equipo.Arma { return p.arma }

// Ataque es el poder de ataque total: el del personaje más el del arma.
// Semana 4: este método «tapa» al Ataque() promovido de Atributos. El del
// struct externo tiene prioridad; al de adentro se llega con p.Atributos.Ataque().
func (p *Personaje) Ataque() int { return p.Atributos.Ataque() + p.arma.Ataque() }

// Magia es el poder mágico total (personaje + arma).
func (p *Personaje) Magia() int { return p.Atributos.Magia() + p.arma.Magia() }

// ElementoAtaque es el elemento del ataque normal: el del arma equipada.
func (p *Personaje) ElementoAtaque() elemento.Elemento { return p.arma.Elemento() }

// Hechizos devuelve una copia de la lista.
// Semana 3 y 5: si devolviéramos p.hechizos, quien llama compartiría el
// arreglo subyacente y podría modificarlo desde afuera.
func (p *Personaje) Hechizos() []Hechizo {
	return append([]Hechizo(nil), p.hechizos...)
}

// --- Setters y métodos que cambian el estado (semana 5) ---

// SetNombre valida antes de asignar: entre 1 y 12 caracteres.
func (p *Personaje) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	// utf8.RuneCountInString cuenta caracteres; len cuenta bytes ("ñ" ocupa 2).
	if n := utf8.RuneCountInString(nombre); n == 0 || n > 12 {
		return fmt.Errorf("%q debe tener entre 1 y 12 caracteres: %w", nombre, ErrNombreInvalido)
	}
	p.nombre = nombre
	return nil
}

// GastarMP descuenta MP solo si alcanza. Si no, no cambia nada y devuelve error.
func (p *Personaje) GastarMP(costo int) error {
	if costo > p.mp {
		return fmt.Errorf("%s necesita %d MP y tiene %d: %w", p.nombre, costo, p.mp, ErrMPInsuficiente)
	}
	p.mp -= costo
	return nil
}

// PuedeUsar dice si la clase del personaje admite el arma.
// Semana 6: p.clase.TipoArma() es una llamada polimórfica: el resultado
// depende del tipo real guardado en la interfaz.
func (p *Personaje) PuedeUsar(a equipo.Arma) bool {
	return a.Tipo() == p.clase.TipoArma()
}

// Equipar cambia el arma y devuelve la anterior para guardarla en el inventario.
// Si el arma no es de su clase, devuelve error y no cambia nada.
func (p *Personaje) Equipar(a equipo.Arma) (equipo.Arma, error) {
	if !p.PuedeUsar(a) {
		return equipo.Arma{}, fmt.Errorf("%s (%s) no puede usar %s (%s): %w",
			p.nombre, p.clase.Nombre(), a.Nombre(), a.Tipo().Nombre(), ErrArmaIncompatible)
	}
	anterior := p.arma
	p.arma = a
	return anterior, nil
}

// RecuperarMP suma MP sin pasar del máximo y devuelve lo que recuperó.
// Semana 6: lo usa el Éter de la tienda (paquete objeto).
func (p *Personaje) RecuperarMP(cantidad int) int {
	if !p.EstaVivo() || cantidad <= 0 {
		return 0
	}
	if p.mp+cantidad > p.mpMax {
		cantidad = p.mpMax - p.mp
	}
	p.mp += cantidad
	return cantidad
}

// RecuperarTodo devuelve vida y MP al máximo.
func (p *Personaje) RecuperarTodo() {
	p.Restaurar() // método promovido desde Atributos (semana 4)
	p.mp = p.mpMax
}
