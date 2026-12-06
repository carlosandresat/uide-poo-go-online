package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Prueba de un handler con httptest.NewRecorder: sin levantar un servidor.
func TestCrearPedido(t *testing.T) {
	rutas := NewTienda().Rutas()
	req := httptest.NewRequest(http.MethodPost, "/pedidos", strings.NewReader(`{"cliente":"Ana","total":12.5}`))
	resp := httptest.NewRecorder()
	rutas.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("esperaba 201 y llegó %d", resp.Code)
	}
	var p Pedido
	if err := json.Unmarshal(resp.Body.Bytes(), &p); err != nil {
		t.Fatalf("la respuesta no es JSON: %v", err)
	}
	if p.ID != 1 || p.Cliente != "Ana" {
		t.Errorf("pedido inesperado: %+v", p)
	}
}

// Prueba de integración con httptest.NewServer: un servidor real en un puerto libre y el cliente http.Get.
func TestPedidoInexistente(t *testing.T) {
	srv := httptest.NewServer(NewTienda().Rutas())
	defer srv.Close()

	res, err := http.Get(srv.URL + "/pedidos/99")
	if err != nil {
		t.Fatalf("error en la solicitud: %v", err)
	}
	cuerpo, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("esperaba 404 y llegó %d (%s)", res.StatusCode, cuerpo)
	}
}

// Escenario de aceptación con concurrencia: 50 clientes crean pedidos a la vez.
// Sin el Mutex, los ID se repetirían o el map fallaría («concurrent map writes»).
func TestCrearEnParalelo(t *testing.T) {
	tienda := NewTienda()
	srv := httptest.NewServer(tienda.Rutas())
	defer srv.Close()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"cliente":"c%d","total":1}`, i)
			res, err := http.Post(srv.URL+"/pedidos", "application/json", strings.NewReader(cuerpo))
			if err == nil {
				res.Body.Close()
			}
		}(i)
	}
	wg.Wait()
	if len(tienda.pedidos) != 50 {
		t.Errorf("esperaba 50 pedidos y hay %d", len(tienda.pedidos))
	}
}
