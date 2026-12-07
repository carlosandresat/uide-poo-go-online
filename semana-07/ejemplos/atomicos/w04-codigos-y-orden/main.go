// w04 · El código de estado y el orden en que se escribe la respuesta.
// Ejecuta:  go run ./w04-codigos-y-orden
// Observa: si escribes el cuerpo ANTES de WriteHeader, el código ya salió como
// 200 y el 201 se ignora (Go avisa «superfluous response.WriteHeader call»).
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func bien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 1. código
	fmt.Fprint(w, `{"creado": true}`) // 2. cuerpo
}

func mal(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `{"creado": true}`) // el cuerpo primero: sale 200
	w.WriteHeader(http.StatusCreated) // demasiado tarde
}

func main() {
	for nombre, h := range map[string]http.HandlerFunc{"orden correcto": bien, "cuerpo primero": mal} {
		srv := httptest.NewServer(h) // servidor real: así se ve el código que viaja
		resp, err := http.Post(srv.URL, "application/json", nil)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%-15s → %d %s\n", nombre, resp.StatusCode, http.StatusText(resp.StatusCode))
		resp.Body.Close()
		srv.Close()
	}
}
