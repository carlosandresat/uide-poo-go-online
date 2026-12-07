// Paquete pedido: un pedido con su número de turno, sus productos y su estado.
//
// Unidad 3 (encapsulación): los campos son privados. El estado solo cambia con
// Avanzar, que valida la transición, y los productos solo se agregan con
// Agregar, que valida la cantidad y que el pedido siga abierto.
package pedido

import (
	"errors"
	"fmt"

	"pollos/menu"
)

var (
	ErrCantidadInvalida = errors.New("la cantidad debe estar entre 1 y 20")
	ErrPedidoCerrado    = errors.New("el pedido ya no se puede modificar")
	ErrTransicion       = errors.New("cambio de estado no permitido")
	ErrSinProductos     = errors.New("el pedido no tiene productos")
	ErrClienteVacio     = errors.New("falta el nombre del cliente")
)

// Estado del pedido. Unidad 1: iota.
type Estado int

const (
	Pendiente Estado = iota // recién pedido, se puede modificar o cancelar
	Listo                   // la cocina lo terminó: sale en la pantalla
	Entregado               // el cliente lo retiró
)

var nombresEstado = map[Estado]string{Pendiente: "pendiente", Listo: "listo", Entregado: "entregado"}

func (e Estado) String() string { return nombresEstado[e] }

// EstadoDesde traduce «listo» a Listo (lo usa el servicio web).
func EstadoDesde(texto string) (Estado, error) {
	for e, n := range nombresEstado {
		if n == texto {
			return e, nil
		}
	}
	return 0, fmt.Errorf("estado %q: %w", texto, ErrTransicion)
}

// Linea es un producto con su cantidad.
type Linea struct {
	Producto menu.Producto
	Cantidad int
}

// Subtotal de la línea, en centavos.
func (l Linea) Subtotal() int { return l.Producto.Precio() * l.Cantidad }

// Pedido de un cliente.
type Pedido struct {
	turno   int // 0 a 99; se muestra con dos dígitos
	cliente string
	lineas  []Linea
	estado  Estado
}

// New crea un pedido pendiente. Unidad 2: constructor con (valor, error).
func New(turno int, cliente string) (*Pedido, error) {
	if cliente == "" {
		return nil, ErrClienteVacio
	}
	if turno < 0 || turno > 99 {
		return nil, fmt.Errorf("turno %d fuera de 00–99", turno)
	}
	return &Pedido{turno: turno, cliente: cliente, estado: Pendiente}, nil
}

// Getters (Unidad 3: sin «Get»).
func (p *Pedido) Turno() string   { return fmt.Sprintf("%02d", p.turno) } // 7 → "07"
func (p *Pedido) Numero() int     { return p.turno }
func (p *Pedido) Cliente() string { return p.cliente }
func (p *Pedido) Estado() Estado  { return p.estado }

// Lineas devuelve una copia para que nadie modifique el pedido desde afuera.
func (p *Pedido) Lineas() []Linea { return append([]Linea(nil), p.lineas...) }

// Agregar suma un producto. Si ya estaba, aumenta la cantidad.
func (p *Pedido) Agregar(prod menu.Producto, cantidad int) error {
	if p.estado != Pendiente {
		return fmt.Errorf("turno %s está %s: %w", p.Turno(), p.estado, ErrPedidoCerrado)
	}
	if cantidad < 1 || cantidad > 20 {
		return fmt.Errorf("%d: %w", cantidad, ErrCantidadInvalida)
	}
	for i := range p.lineas {
		if p.lineas[i].Producto.Codigo() == prod.Codigo() {
			p.lineas[i].Cantidad += cantidad
			return nil
		}
	}
	p.lineas = append(p.lineas, Linea{prod, cantidad})
	return nil
}

// Total del pedido en centavos. Polimorfismo: Precio() de cualquier Producto.
func (p *Pedido) Total() int {
	total := 0
	for _, l := range p.lineas {
		total += l.Subtotal()
	}
	return total
}

// Avanzar cambia el estado solo hacia adelante: pendiente → listo → entregado.
func (p *Pedido) Avanzar(nuevo Estado) error {
	if nuevo != p.estado+1 {
		return fmt.Errorf("turno %s: de %s a %s: %w", p.Turno(), p.estado, nuevo, ErrTransicion)
	}
	if p.estado == Pendiente && len(p.lineas) == 0 {
		return fmt.Errorf("turno %s: %w", p.Turno(), ErrSinProductos)
	}
	p.estado = nuevo
	return nil
}
