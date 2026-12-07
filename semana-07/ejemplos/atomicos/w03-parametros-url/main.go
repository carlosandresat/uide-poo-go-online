// w03 · Parámetros de la URL (query string): /combates?enemigo=golem&n=3
// Ejecuta:  go run ./w03-parametros-url
// Observa: lo que va después de ? no es parte de la ruta. Se lee con
// r.URL.Query().Get, que devuelve "" si la clave no viene.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func combates(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	enemigo := q.Get("enemigo")
	if enemigo == "" {
		enemigo = "(al azar)"
	}
	fmt.Fprintf(w, "enemigo=%s n=%q", enemigo, q.Get("n"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /combates", combates)
	for _, url := range []string{"/combates?enemigo=golem&n=3", "/combates?n=10", "/combates"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		fmt.Printf("%-28s → %d %s\n", url, rec.Code, rec.Body.String())
	}
}
