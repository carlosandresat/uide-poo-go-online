// Paquete local: la pollería en funcionamiento (los pedidos del día).
//
// Unidad 4 (concurrencia): el servidor web atiende cada solicitud en su propia
// goroutine, así que varias pueden llegar aquí a la vez. Todos los métodos
// toman el Mutex: así dos clientes nunca reciben el mismo turno ni se pierde
// un pedido. Los métodos devuelven copias (Vista), nunca el *Pedido interno,
// para que nadie lo lea sin el candado.
package local

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"pollos/menu"
	"pollos/pedido"
)

const Turnos = 100 // del 00 al 99

var (
	ErrPedidoInexistente = errors.New("no hay un pedido con ese turno")
	ErrSinTurnos         = errors.New("los 100 turnos están ocupados por pedidos sin entregar")
)

// Item es lo que llega para agregar a un pedido: código del menú y cantidad.
type Item struct {
	Codigo   string
	Cantidad int
}

// Vista es una copia de un pedido, segura para leer fuera del candado.
type Vista struct {
	Turno   string
	Cliente string
	Estado  string
	Lineas  []pedido.Linea
	Total   int
}

// Resumen del día.
type Resumen struct {
	Entregados int
	Vendido    int            // centavos, solo pedidos entregados
	Unidades   map[string]int // código → unidades entregadas
}

type Local struct {
	mu        sync.Mutex
	menu      *menu.Menu
	pedidos   map[int]*pedido.Pedido // turno → pedido
	siguiente int                    // próximo turno a entregar: 0..99
}

func New(m *menu.Menu) *Local {
	return &Local{menu: m, pedidos: make(map[int]*pedido.Pedido)}
}

func vista(p *pedido.Pedido) Vista {
	return Vista{Turno: p.Turno(), Cliente: p.Cliente(), Estado: p.Estado().String(), Lineas: p.Lineas(), Total: p.Total()}
}

// Crear registra un pedido con el siguiente turno. Después del 99 vuelve al 00.
// Un turno solo se reutiliza si su pedido anterior ya se entregó.
func (l *Local) Crear(cliente string, items []Item) (Vista, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if anterior, ok := l.pedidos[l.siguiente]; ok && anterior.Estado() != pedido.Entregado {
		return Vista{}, ErrSinTurnos
	}
	p, err := pedido.New(l.siguiente, cliente)
	if err != nil {
		return Vista{}, err
	}
	if len(items) == 0 {
		return Vista{}, pedido.ErrSinProductos
	}
	if err := l.agregar(p, items); err != nil {
		return Vista{}, err // si un producto falla, no se registra nada
	}
	l.pedidos[l.siguiente] = p
	l.siguiente = (l.siguiente + 1) % Turnos
	return vista(p), nil
}

// agregar valida todos los productos y los suma al pedido. Se llama con mu tomado.
func (l *Local) agregar(p *pedido.Pedido, items []Item) error {
	for _, it := range items {
		prod, err := l.menu.Buscar(it.Codigo)
		if err != nil {
			return err
		}
		if err := p.Agregar(prod, it.Cantidad); err != nil {
			return err
		}
	}
	return nil
}

// buscar devuelve el pedido de un turno. Se llama con mu tomado.
func (l *Local) buscar(turno int) (*pedido.Pedido, error) {
	p, ok := l.pedidos[turno]
	if !ok {
		return nil, fmt.Errorf("turno %02d: %w", turno, ErrPedidoInexistente)
	}
	return p, nil
}

func (l *Local) Ver(turno int) (Vista, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, err := l.buscar(turno)
	if err != nil {
		return Vista{}, err
	}
	return vista(p), nil
}

// Listar devuelve los pedidos en orden de turno; con estado != "", solo esos.
func (l *Local) Listar(estado string) []Vista {
	l.mu.Lock()
	defer l.mu.Unlock()
	lista := []Vista{}
	for _, p := range l.pedidos {
		if estado == "" || p.Estado().String() == estado {
			lista = append(lista, vista(p))
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Turno < lista[j].Turno })
	return lista
}

// AgregarItems suma productos a un pedido pendiente.
func (l *Local) AgregarItems(turno int, items []Item) (Vista, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, err := l.buscar(turno)
	if err != nil {
		return Vista{}, err
	}
	if err := l.agregar(p, items); err != nil {
		return Vista{}, err
	}
	return vista(p), nil
}

// CambiarEstado avanza el pedido: pendiente → listo → entregado.
func (l *Local) CambiarEstado(turno int, nuevo pedido.Estado) (Vista, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, err := l.buscar(turno)
	if err != nil {
		return Vista{}, err
	}
	if err := p.Avanzar(nuevo); err != nil {
		return Vista{}, err
	}
	return vista(p), nil
}

// Cancelar elimina un pedido que todavía está pendiente.
func (l *Local) Cancelar(turno int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, err := l.buscar(turno)
	if err != nil {
		return err
	}
	if p.Estado() != pedido.Pendiente {
		return fmt.Errorf("turno %s está %s: %w", p.Turno(), p.Estado(), pedido.ErrPedidoCerrado)
	}
	delete(l.pedidos, turno)
	return nil
}

// Resumen suma lo entregado en el día.
func (l *Local) Resumen() Resumen {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := Resumen{Unidades: map[string]int{}}
	for _, p := range l.pedidos {
		if p.Estado() != pedido.Entregado {
			continue
		}
		r.Entregados++
		r.Vendido += p.Total()
		for _, ln := range p.Lineas() {
			r.Unidades[ln.Producto.Codigo()] += ln.Cantidad
		}
	}
	return r
}
