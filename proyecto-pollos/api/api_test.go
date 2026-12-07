package api

// Pruebas de servicios (httptest) y escenarios de aceptación.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"pollos/local"
	"pollos/menu"
)

func nuevo() *http.ServeMux {
	m := menu.New()
	return New(m, local.New(m)).Rutas()
}

func pedir(rutas http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rutas.ServeHTTP(rec, httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)))
	return rec
}

const pedidoAna = `{"cliente": "Ana", "productos": [{"codigo": "medio", "cantidad": 1}, {"codigo": "cola", "cantidad": 2}]}`

// Una fila por solicitud, en orden, sobre el mismo local.
func TestServicios(t *testing.T) {
	casos := []struct {
		metodo, ruta, cuerpo string
		codigo               int
	}{
		{"GET", "/menu", "", 200},
		{"POST", "/pedidos", pedidoAna, 201}, // turno 00
		{"POST", "/pedidos", `{"cliente": "", "productos": [{"codigo": "cuarto", "cantidad": 1}]}`, 400},   // sin cliente
		{"POST", "/pedidos", `{"cliente": "Luis", "productos": [{"codigo": "pato", "cantidad": 1}]}`, 404}, // no está en el menú
		{"POST", "/pedidos", `{"cliente": "Luis", "productos": []}`, 400},                                  // sin productos
		{"POST", "/pedidos", `hola`, 400}, // no es JSON
		{"GET", "/pedidos", "", 200},
		{"GET", "/pedidos/00", "", 200},
		{"GET", "/pedidos/5", "", 404},
		{"GET", "/pedidos/abc", "", 400},
		{"POST", "/pedidos/00/productos", `[{"codigo": "papas-m", "cantidad": 1}]`, 200},
		{"PUT", "/pedidos/00/estado", `{"estado": "entregado"}`, 409}, // no puede saltarse «listo»
		{"PUT", "/pedidos/00/estado", `{"estado": "listo"}`, 200},
		{"POST", "/pedidos/00/productos", `[{"codigo": "arroz", "cantidad": 1}]`, 409}, // ya está listo
		{"DELETE", "/pedidos/00", "", 409},                                             // solo se cancela un pendiente
		{"GET", "/pantalla", "", 200},
		{"GET", "/resumen", "", 200},
		{"PATCH", "/menu", "", 405},
	}
	rutas := nuevo()
	for _, c := range casos {
		rec := pedir(rutas, c.metodo, c.ruta, c.cuerpo)
		if rec.Code != c.codigo {
			t.Errorf("%s %s %s → %d; quiero %d. Cuerpo: %s", c.metodo, c.ruta, c.cuerpo, rec.Code, c.codigo, rec.Body)
		}
	}
}

// Escenario de aceptación: lo que haría un cliente de principio a fin.
//  1. Ana pide medio pollo y dos colas: recibe el turno 00 y paga $10,50.
//  2. Se arrepiente y agrega papas medianas: $12,50.
//  3. La cocina marca el pedido como listo: aparece en la pantalla.
//  4. Ana lo retira: el resumen del día suma $12,50 y 1 medio pollo.
func TestAceptacionPedidoCompleto(t *testing.T) {
	rutas := nuevo()
	var p PedidoJSON

	rec := pedir(rutas, "POST", "/pedidos", pedidoAna)
	json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 201 || p.Turno != "00" || p.Total != 10.50 {
		t.Fatalf("1. crear: %d, turno %q, total %.2f; quiero 201, 00 y 10.50", rec.Code, p.Turno, p.Total)
	}

	rec = pedir(rutas, "POST", "/pedidos/00/productos", `[{"codigo": "papas-m", "cantidad": 1}]`)
	json.Unmarshal(rec.Body.Bytes(), &p)
	if p.Total != 12.50 {
		t.Fatalf("2. agregar papas: total %.2f; quiero 12.50", p.Total)
	}

	pedir(rutas, "PUT", "/pedidos/00/estado", `{"estado": "listo"}`)
	var pantalla PantallaJSON
	json.Unmarshal(pedir(rutas, "GET", "/pantalla", "").Body.Bytes(), &pantalla)
	if len(pantalla.Listos) != 1 || pantalla.Listos[0] != "00" {
		t.Fatalf("3. pantalla: listos %v; quiero [00]", pantalla.Listos)
	}

	pedir(rutas, "PUT", "/pedidos/00/estado", `{"estado": "entregado"}`)
	var r ResumenJSON
	json.Unmarshal(pedir(rutas, "GET", "/resumen", "").Body.Bytes(), &r)
	if r.Entregados != 1 || r.Vendido != 12.50 || r.Unidades["medio"] != 1 {
		t.Fatalf("4. resumen: %+v; quiero 1 entregado, 12.50 y 1 medio", r)
	}
}

// Escenario de aceptación: después del 99 viene el 00, si el 00 ya se entregó.
func TestAceptacionTurnoVuelveACero(t *testing.T) {
	rutas := nuevo()
	for i := 0; i < 100; i++ {
		pedir(rutas, "POST", "/pedidos", pedidoAna)
	}
	if rec := pedir(rutas, "POST", "/pedidos", pedidoAna); rec.Code != http.StatusConflict {
		t.Fatalf("pedido 101 con los 100 turnos ocupados: %d; quiero 409", rec.Code)
	}
	pedir(rutas, "PUT", "/pedidos/00/estado", `{"estado": "listo"}`)
	pedir(rutas, "PUT", "/pedidos/00/estado", `{"estado": "entregado"}`)
	var p PedidoJSON
	rec := pedir(rutas, "POST", "/pedidos", pedidoAna)
	json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 201 || p.Turno != "00" {
		t.Fatalf("con el 00 entregado: %d, turno %q; quiero 201 y 00", rec.Code, p.Turno)
	}
}

// Concurrencia: 100 clientes piden al mismo tiempo, cada uno en su goroutine
// (como en el servidor real). Cada uno debe recibir un turno distinto, del 00
// al 99, sin repetir ni perder ninguno.
func TestCienPedidosSimultaneos(t *testing.T) {
	rutas := nuevo()
	var wg sync.WaitGroup
	turnos := make(chan string, 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"cliente": "cliente %d", "productos": [{"codigo": "cuarto", "cantidad": 1}]}`, i)
			rec := pedir(rutas, "POST", "/pedidos", cuerpo)
			var p PedidoJSON
			json.Unmarshal(rec.Body.Bytes(), &p)
			turnos <- p.Turno
		}()
	}
	wg.Wait()
	close(turnos)

	vistos := map[string]int{}
	for tu := range turnos {
		vistos[tu]++
	}
	for tu, n := range vistos {
		if n > 1 {
			t.Errorf("el turno %q se entregó a %d clientes", tu, n)
		}
	}
	var lista []PedidoJSON
	json.Unmarshal(pedir(rutas, "GET", "/pedidos", "").Body.Bytes(), &lista)
	if len(vistos) != 100 || len(lista) != 100 {
		t.Errorf("%d turnos distintos y %d pedidos guardados; quiero 100 y 100", len(vistos), len(lista))
	}
}

// Prueba de punta a punta con un servidor real y un cliente HTTP.
func TestMenuConServidor(t *testing.T) {
	srv := httptest.NewServer(nuevo())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/menu")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var menu []ProductoJSON
	json.NewDecoder(resp.Body).Decode(&menu)
	if resp.StatusCode != 200 || len(menu) != 11 || menu[0].Codigo != "octavo" {
		t.Errorf("%d y %d productos (el primero %q); quiero 200, 11 y octavo", resp.StatusCode, len(menu), menu[0].Codigo)
	}
}
