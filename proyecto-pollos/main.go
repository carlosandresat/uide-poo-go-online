// Pollería: sistema de turnos de pedidos de pollos asados como servicio web.
// Ejecutar: go run .   →   http://localhost:8080/menu
package main

import (
	"log"
	"net/http"

	"pollos/api"
	"pollos/local"
	"pollos/menu"
)

func main() {
	m := menu.New()
	a := api.New(m, local.New(m))
	log.Println("Pollería en http://localhost:8080 (prueba GET /menu)")
	log.Fatal(http.ListenAndServe(":8080", a.Rutas()))
}
