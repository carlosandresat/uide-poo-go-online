// w11 · Un patrón SIN método atiende cualquier método; el handler mira r.Method.
// Ejecuta:  go run ./w11-handler-sin-metodo
// Observa: GET, POST y DELETE llegan al mismo handler. Antes de Go 1.22 era la
// única forma con net/http (o se usaba gorilla/mux para filtrar métodos).
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/estado", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			http.Error(w, "no se puede borrar el estado", http.StatusMethodNotAllowed)
			return
		}
		fmt.Fprint(w, "llegó un ", r.Method)
	})
	for _, m := range []string{"GET", "POST", "DELETE"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(m, "/estado", nil))
		fmt.Printf("%-6s /estado → %d %s\n", m, rec.Code, rec.Body.String())
	}
}
