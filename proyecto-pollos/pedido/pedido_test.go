package pedido

import (
	"errors"
	"testing"

	"pollos/menu"
)

// Pruebas unitarias: las reglas del pedido, sin servidor.

func producto(t *testing.T, codigo string) menu.Producto {
	t.Helper()
	p, err := menu.New().Buscar(codigo)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTurnoConDosDigitos(t *testing.T) {
	casos := []struct {
		turno  int
		quiero string
	}{
		{0, "00"}, {7, "07"}, {42, "42"}, {99, "99"},
	}
	for _, c := range casos {
		p, err := New(c.turno, "Ana")
		if err != nil {
			t.Fatal(err)
		}
		if p.Turno() != c.quiero {
			t.Errorf("turno %d se muestra %q; quiero %q", c.turno, p.Turno(), c.quiero)
		}
	}
	if _, err := New(100, "Ana"); err == nil {
		t.Error("el turno 100 debería ser inválido")
	}
}

func TestTotalYCantidades(t *testing.T) {
	p, _ := New(1, "Ana")
	p.Agregar(producto(t, "medio"), 1)   // 8,50
	p.Agregar(producto(t, "cola"), 2)    // 2 × 1,00
	p.Agregar(producto(t, "papas-p"), 1) // 1,25
	p.Agregar(producto(t, "cola"), 1)    // se suma a la línea de cola
	if got := p.Total(); got != 1275 {
		t.Errorf("total %d centavos; quiero 1275 (8,50 + 3 × 1,00 + 1,25)", got)
	}
	if n := len(p.Lineas()); n != 3 {
		t.Errorf("%d líneas; quiero 3 (la cola se agrupa)", n)
	}
	if err := p.Agregar(producto(t, "agua"), 0); !errors.Is(err, ErrCantidadInvalida) {
		t.Errorf("cantidad 0: error %v; quiero ErrCantidadInvalida", err)
	}
}

func TestEstados(t *testing.T) {
	p, _ := New(3, "Luis")
	if err := p.Avanzar(Listo); !errors.Is(err, ErrSinProductos) {
		t.Errorf("listo sin productos: %v; quiero ErrSinProductos", err)
	}
	p.Agregar(producto(t, "cuarto"), 1)
	if err := p.Avanzar(Entregado); !errors.Is(err, ErrTransicion) {
		t.Errorf("saltar a entregado: %v; quiero ErrTransicion", err)
	}
	if err := p.Avanzar(Listo); err != nil {
		t.Fatal(err)
	}
	if err := p.Agregar(producto(t, "arroz"), 1); !errors.Is(err, ErrPedidoCerrado) {
		t.Errorf("agregar a un pedido listo: %v; quiero ErrPedidoCerrado", err)
	}
	if err := p.Avanzar(Entregado); err != nil || p.Estado() != Entregado {
		t.Errorf("entregar: %v, estado %s", err, p.Estado())
	}
}
