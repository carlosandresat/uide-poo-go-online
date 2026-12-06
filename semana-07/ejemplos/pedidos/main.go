// Caso en vivo de la semana 7: un servicio REST con estado compartido.
// Ejecutar desde esta carpeta: go run .
// Probar en otra terminal:
//
//	curl http://localhost:8080/pedidos
//	curl -X POST -d "{\"cliente\":\"Ana\",\"total\":12.5}" http://localhost:8080/pedidos
//	curl http://localhost:8080/pedidos/1
//	curl "http://localhost:8080/pedidos?cliente=Ana"
//
// Pruebas: go test -v
package main

import (
	"log"
	"net/http"
)

func main() {
	tienda := NewTienda()
	log.Println("Escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", tienda.Rutas()))
}
