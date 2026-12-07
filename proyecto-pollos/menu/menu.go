// Paquete menu: lo que vende la pollería.
//
// Unidad 3 (interfaces): Pollo, Bebida y Extra son tipos distintos, pero los
// tres cumplen la interfaz Producto. El pedido y el menú trabajan con
// Producto y no necesitan saber cuál es cuál (polimorfismo).
package menu

import (
	"errors"
	"fmt"
	"sort"
)

// ErrProductoInexistente: se pidió un código que no está en el menú.
var ErrProductoInexistente = errors.New("ese producto no está en el menú")

// Categoria agrupa los productos en el menú. Unidad 1: constantes con iota.
type Categoria int

const (
	CatPollo Categoria = iota
	CatBebida
	CatExtra
)

func (c Categoria) String() string {
	switch c {
	case CatPollo:
		return "pollo"
	case CatBebida:
		return "bebida"
	default:
		return "extra"
	}
}

// Producto es cualquier cosa que se pueda pedir.
// Los precios van en centavos (int) para no arrastrar errores de redondeo de float64.
type Producto interface {
	Codigo() string
	Nombre() string
	Precio() int
	Categoria() Categoria
}

// --- Pollo: una porción de pollo asado ---

// Fraccion del pollo. Unidad 1: iota.
type Fraccion int

const (
	Octavo Fraccion = iota
	Cuarto
	Medio
	Entero
)

var nombresFraccion = [...]string{"1/8 de pollo", "1/4 de pollo", "1/2 pollo", "Pollo entero"}

type Pollo struct {
	codigo   string
	fraccion Fraccion
	precio   int
}

func (p Pollo) Codigo() string       { return p.codigo }
func (p Pollo) Nombre() string       { return nombresFraccion[p.fraccion] }
func (p Pollo) Precio() int          { return p.precio }
func (p Pollo) Categoria() Categoria { return CatPollo }

// --- Bebida ---

type Bebida struct {
	codigo, nombre string
	mililitros     int
	precio         int
}

func (b Bebida) Codigo() string       { return b.codigo }
func (b Bebida) Nombre() string       { return fmt.Sprintf("%s %d ml", b.nombre, b.mililitros) }
func (b Bebida) Precio() int          { return b.precio }
func (b Bebida) Categoria() Categoria { return CatBebida }

// --- Extra: papas, ensalada, arroz ---

type Extra struct {
	codigo, nombre string
	precio         int
}

func (e Extra) Codigo() string       { return e.codigo }
func (e Extra) Nombre() string       { return e.nombre }
func (e Extra) Precio() int          { return e.precio }
func (e Extra) Categoria() Categoria { return CatExtra }

// Menu guarda los productos por código. Unidad 2: map para buscar rápido.
// No cambia después de crearse, así que se puede leer desde varias goroutines
// sin Mutex.
type Menu struct {
	productos map[string]Producto
}

// New arma el menú de la pollería.
func New() *Menu {
	lista := []Producto{
		Pollo{"octavo", Octavo, 275},
		Pollo{"cuarto", Cuarto, 450},
		Pollo{"medio", Medio, 850},
		Pollo{"entero", Entero, 1600},
		Bebida{"cola", "Cola", 500, 100},
		Bebida{"jugo", "Jugo natural", 400, 150},
		Bebida{"agua", "Agua", 500, 75},
		Extra{"papas-p", "Papas fritas pequeñas", 125},
		Extra{"papas-m", "Papas fritas medianas", 200},
		Extra{"ensalada", "Ensalada", 150},
		Extra{"arroz", "Arroz", 100},
	}
	m := &Menu{productos: make(map[string]Producto, len(lista))}
	for _, p := range lista {
		m.productos[p.Codigo()] = p
	}
	return m
}

// Buscar devuelve el producto con ese código o ErrProductoInexistente.
func (m *Menu) Buscar(codigo string) (Producto, error) {
	p, ok := m.productos[codigo] // Unidad 2: «coma ok»
	if !ok {
		return nil, fmt.Errorf("%q: %w", codigo, ErrProductoInexistente)
	}
	return p, nil
}

// Productos devuelve el menú ordenado por categoría y precio.
func (m *Menu) Productos() []Producto {
	lista := make([]Producto, 0, len(m.productos))
	for _, p := range m.productos {
		lista = append(lista, p)
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Categoria() != lista[j].Categoria() {
			return lista[i].Categoria() < lista[j].Categoria()
		}
		return lista[i].Precio() < lista[j].Precio()
	})
	return lista
}
