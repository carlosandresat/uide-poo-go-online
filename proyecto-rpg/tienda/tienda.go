// Paquete tienda: el catálogo de armas y objetos, y la compra y venta.
package tienda

import (
	"errors"
	"fmt"

	"rpg/elemento"
	"rpg/equipo"
	"rpg/grupo"
	"rpg/objeto"
)

var (
	ErrProductoInexistente = errors.New("ese producto no existe")
	ErrProductoDesconocido = errors.New("la tienda no sabe guardar ese producto")
)

// Articulo es cualquier cosa que se pueda vender.
//
// Semana 6: la interfaz se declara donde se USA (aquí, en la tienda), no
// donde se implementa. equipo.Arma y objeto.Pocion no saben que existe
// Articulo: la cumplen porque ya tenían estos tres métodos.
type Articulo interface {
	Nombre() string
	Precio() int
	Descripcion() string
}

// Tienda vende un catálogo fijo de armas y pociones.
// Semana 6: un solo slice guarda productos de tipos distintos, porque el
// tipo de sus elementos es la interfaz Articulo.
type Tienda struct {
	catalogo []Articulo
}

// New arma el catálogo. Si algún producto es inválido, devuelve el error.
func New() (*Tienda, error) {
	// Semana 3: slice de structs anónimos para escribir el catálogo como una tabla.
	armas := []struct {
		nombre        string
		tipo          equipo.TipoArma
		ataque, magia int
		elem          elemento.Elemento
		precio        int
	}{
		{"Espada larga", equipo.Espada, 8, 0, elemento.Fisico, 80},
		{"Espada de fuego", equipo.Espada, 7, 0, elemento.Fuego, 140},
		{"Espada de luz", equipo.Espada, 9, 2, elemento.Luz, 200},
		{"Báculo sagrado", equipo.Baculo, 2, 6, elemento.Fisico, 90},
		{"Báculo del alba", equipo.Baculo, 3, 10, elemento.Luz, 180},
		{"Vara rúnica", equipo.Vara, 1, 7, elemento.Fisico, 100},
		{"Vara del trueno", equipo.Vara, 2, 11, elemento.Rayo, 190},
	}
	pociones := []struct {
		nombre           string
		vida, mp, precio int
	}{
		{"Poción", 40, 0, 15},
		{"Poción grande", 90, 0, 35},
		{"Éter", 0, 20, 30},
	}

	t := &Tienda{}
	for _, d := range armas {
		a, err := equipo.NewArma(d.nombre, d.tipo, d.ataque, d.magia, d.elem, d.precio)
		if err != nil {
			return nil, fmt.Errorf("catálogo de la tienda: %w", err)
		}
		t.catalogo = append(t.catalogo, a) // un equipo.Arma entra como Articulo
	}
	for _, d := range pociones {
		p, err := objeto.NewPocion(d.nombre, d.vida, d.mp, d.precio)
		if err != nil {
			return nil, fmt.Errorf("catálogo de la tienda: %w", err)
		}
		t.catalogo = append(t.catalogo, p) // y un objeto.Pocion también
	}
	return t, nil
}

// Catalogo devuelve una copia de los productos en venta.
func (t *Tienda) Catalogo() []Articulo {
	return append([]Articulo(nil), t.catalogo...)
}

// Comprar cobra al grupo y guarda el producto donde corresponde.
// Semana 5: propagación de errores con %w.
func (t *Tienda) Comprar(g *grupo.Grupo, i int) (Articulo, error) {
	if i < 0 || i >= len(t.catalogo) {
		return nil, fmt.Errorf("producto %d: %w", i+1, ErrProductoInexistente)
	}
	art := t.catalogo[i]

	// Semana 6: switch de tipos. art es un Articulo; para guardarlo hay que
	// saber qué tipo concreto lleva adentro (un arma va al inventario y una
	// poción a la bolsa). Es la versión con varios casos de la aserción art.(T).
	// Se revisa ANTES de cobrar, para no cobrar algo que no se puede guardar.
	switch art.(type) {
	case equipo.Arma, objeto.Pocion:
	default:
		return nil, fmt.Errorf("%s: %w", art.Nombre(), ErrProductoDesconocido)
	}
	if err := g.GastarMonedas(art.Precio()); err != nil {
		return nil, fmt.Errorf("no se pudo comprar %s: %w", art.Nombre(), err)
	}
	switch v := art.(type) { // v ya tiene el tipo concreto de cada caso
	case equipo.Arma:
		g.AgregarArma(v)
	case objeto.Pocion:
		g.AgregarObjeto(v)
	}
	return art, nil
}

// PrecioVenta: la tienda paga la mitad del precio.
// Semana 6: recibe la interfaz, así que sirve para cualquier Articulo.
func PrecioVenta(a Articulo) int { return a.Precio() / 2 }

// Vender saca un arma del inventario y paga la mitad de su precio.
func (t *Tienda) Vender(g *grupo.Grupo, i int) (equipo.Arma, int, error) {
	a, err := g.SacarArma(i)
	if err != nil {
		return equipo.Arma{}, 0, fmt.Errorf("no se pudo vender: %w", err)
	}
	pago := PrecioVenta(a)
	if err := g.GanarMonedas(pago); err != nil {
		return equipo.Arma{}, 0, err
	}
	return a, pago, nil
}
