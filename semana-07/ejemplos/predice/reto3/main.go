// Reto 3: predice qué responde cada ruta y luego compruébalo con go run main.go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /estado", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("GET /eco/{palabra}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.PathValue("palabra"), "-", r.URL.Query().Get("veces"))
	})

	for _, ruta := range []string{"/estado", "/eco/hola?veces=2", "/nada"} {
		resp := httptest.NewRecorder()
		mux.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, ruta, nil))
		fmt.Println(ruta, resp.Code, resp.Body.String())
	}
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/estado", nil))
	fmt.Println("POST /estado", resp.Code)
}
