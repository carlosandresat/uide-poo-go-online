package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Prueba de un servicio sin levantar el servidor: httptest simula la solicitud y graba la respuesta.
func TestCrearYListar(t *testing.T) {
	c := &Catalogo{}

	pedido := httptest.NewRequest(http.MethodPost, "/productos", strings.NewReader(`{"nombre":"Lápiz","precio":0.5}`))
	resp := httptest.NewRecorder()
	c.manejar(resp, pedido)
	if resp.Code != http.StatusCreated {
		t.Fatalf("esperaba 201 y llegó %d", resp.Code)
	}

	resp = httptest.NewRecorder()
	c.manejar(resp, httptest.NewRequest(http.MethodGet, "/productos", nil))
	if !strings.Contains(resp.Body.String(), `"nombre":"Lápiz"`) {
		t.Errorf("el listado no trae el producto: %s", resp.Body.String())
	}
}

func TestJSONInvalido(t *testing.T) {
	c := &Catalogo{}
	resp := httptest.NewRecorder()
	c.manejar(resp, httptest.NewRequest(http.MethodPost, "/productos", strings.NewReader(`{malo`)))
	if resp.Code != http.StatusBadRequest {
		t.Errorf("esperaba 400 y llegó %d", resp.Code)
	}
}
