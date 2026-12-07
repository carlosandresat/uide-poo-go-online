package tienda

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEstadoConServidor(t *testing.T) {
	srv := httptest.NewServer(Rutas())
	defer srv.Close()
	t.Log("servidor de prueba en", srv.URL)

	resp, err := http.Get(srv.URL + "/estado")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || string(cuerpo) != "abierta" {
		t.Errorf("respondió %d %q; quiero 200 \"abierta\"", resp.StatusCode, cuerpo)
	}
}
