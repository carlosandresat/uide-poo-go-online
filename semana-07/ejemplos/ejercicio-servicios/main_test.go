package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListar(t *testing.T) {
	a := &Almacen{elementos: map[int]Elemento{1: {ID: 1, Nombre: "ejemplo"}}}
	resp := httptest.NewRecorder()
	a.rutas().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/elementos", nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("esperaba 200 y llegó %d", resp.Code)
	}
}
