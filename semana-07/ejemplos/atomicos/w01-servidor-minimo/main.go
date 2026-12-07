// w01 · El servidor más pequeño: registrar una ruta e iniciar.
// Ejecuta:  go run ./w01-servidor-minimo
// Abre http://localhost:8081/estado en el navegador (o curl). Ctrl+C para cerrar.
// Observa: son dos pasos, HandleFunc (registrar) y ListenAndServe (iniciar).
package main

import (
	"fmt"
	"net/http"
)

func estado(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"estado": "en línea"}`)
}

func main() {
	http.HandleFunc("GET /estado", estado) // 1. registrar
	fmt.Println("escuchando en http://localhost:8081/estado")
	if err := http.ListenAndServe(":8081", nil); err != nil { // 2. iniciar (se queda aquí)
		fmt.Println("error:", err)
	}
}
