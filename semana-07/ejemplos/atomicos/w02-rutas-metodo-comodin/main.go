// w02 · El enrutador: método + ruta, comodín {n} y quién responde 404 o 405.
// Ejecuta:  go run ./w02-rutas-metodo-comodin
// No abre ningún puerto: usa httptest para mandar solicitudes y mostrar el código.
// Observa: /mochila/7 llega al handler (que decide el 404); DELETE da 405 y
// /posada da 404 sin que se ejecute ningún handler (responde el enrutador).
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

var mochila = []string{"espada", "escudo", "poción"}

func verObjeto(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n")) // el comodín, como texto
	if err != nil || n < 1 || n > len(mochila) {
		http.Error(w, "no hay objeto "+r.PathValue("n"), http.StatusNotFound)
		return
	}
	fmt.Fprint(w, mochila[n-1])
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mochila/{n}", verObjeto)

	solicitudes := [][2]string{
		{"GET", "/mochila/2"}, {"GET", "/mochila/7"}, {"DELETE", "/mochila/2"}, {"GET", "/posada"},
	}
	for _, s := range solicitudes {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(s[0], s[1], nil))
		fmt.Printf("%-6s %-11s → %d %s", s[0], s[1], rec.Code, rec.Body.String())
		if rec.Body.Len() == 0 || rec.Body.Bytes()[rec.Body.Len()-1] != '\n' {
			fmt.Println()
		}
	}
}
