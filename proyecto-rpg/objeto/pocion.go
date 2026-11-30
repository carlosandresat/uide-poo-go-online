// Paquete objeto: objetos que se consumen, como las pociones.
// Semana 6: es nuevo. La tienda lo vende junto con las armas gracias a una
// interfaz (tienda.Articulo).
package objeto

import (
	"errors"
	"fmt"

	"rpg/personaje"
)

var (
	ErrPocionInvalida = errors.New("poción inválida")
	ErrNoSirve        = errors.New("la poción no tendría efecto")
)

// Pocion recupera vida, MP o las dos cosas.
type Pocion struct {
	nombre string
	vida   int
	mp     int
	precio int
}

// NewPocion valida y crea una poción.
func NewPocion(nombre string, vida, mp, precio int) (Pocion, error) {
	if nombre == "" || vida < 0 || mp < 0 || precio < 0 || vida+mp == 0 {
		return Pocion{}, fmt.Errorf("%q: %w", nombre, ErrPocionInvalida)
	}
	return Pocion{nombre: nombre, vida: vida, mp: mp, precio: precio}, nil
}

// Semana 6: Nombre, Precio y Descripcion son los mismos métodos que tiene
// equipo.Arma. Por eso Pocion y Arma cumplen tienda.Articulo sin saberlo.

func (p Pocion) Nombre() string { return p.nombre }
func (p Pocion) Precio() int    { return p.precio }

func (p Pocion) Descripcion() string {
	switch {
	case p.vida > 0 && p.mp > 0:
		return fmt.Sprintf("%-18s objeto  +%d vida, +%d MP", p.nombre, p.vida, p.mp)
	case p.mp > 0:
		return fmt.Sprintf("%-18s objeto  +%d MP", p.nombre, p.mp)
	default:
		return fmt.Sprintf("%-18s objeto  +%d vida", p.nombre, p.vida)
	}
}

// Usar aplica la poción a un personaje. Si no tendría efecto (caído, o con
// todo al máximo), devuelve error y la poción no se gasta.
func (p Pocion) Usar(objetivo *personaje.Personaje) (string, error) {
	if !objetivo.EstaVivo() {
		return "", fmt.Errorf("%s está caído: %w", objetivo.Nombre(), ErrNoSirve)
	}
	faltaVida := objetivo.Vida() < objetivo.VidaMax()
	faltaMP := objetivo.MP() < objetivo.MPMax()
	if !(p.vida > 0 && faltaVida) && !(p.mp > 0 && faltaMP) {
		return "", fmt.Errorf("%s ya está al máximo: %w", objetivo.Nombre(), ErrNoSirve)
	}
	vida := objetivo.Curar(p.vida)
	mp := objetivo.RecuperarMP(p.mp)
	texto := objetivo.Nombre() + " recupera"
	if vida > 0 {
		texto += fmt.Sprintf(" %d de vida", vida)
	}
	if vida > 0 && mp > 0 {
		texto += " y"
	}
	if mp > 0 {
		texto += fmt.Sprintf(" %d de MP", mp)
	}
	return texto + ".", nil
}
