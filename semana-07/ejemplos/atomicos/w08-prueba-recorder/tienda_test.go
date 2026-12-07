package tienda

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCatalogo(t *testing.T) {
	req := httptest.NewRequest("GET", "/catalogo", nil)
	rec := httptest.NewRecorder()
	Rutas().ServeHTTP(rec, req) // directo, en memoria

	if rec.Code != http.StatusOK {
		t.Fatalf("código %d; quiero 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Éter") {
		t.Errorf("cuerpo %q; debería traer el Éter", rec.Body.String())
	}
}

func TestMetodoEquivocado(t *testing.T) {
	rec := httptest.NewRecorder()
	Rutas().ServeHTTP(rec, httptest.NewRequest("POST", "/catalogo", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("código %d; quiero 405", rec.Code)
	}
}
