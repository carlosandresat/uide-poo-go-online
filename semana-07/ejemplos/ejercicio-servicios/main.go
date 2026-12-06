// Ejercicio de la semana 7 (salas y grabación): dos servicios de TU sistema con su prueba.
// Ejecutar: go run .   ·   Pruebas: go test -v
//  1. Cambia Elemento por la entidad principal de tu sistema.
//  2. Completa crear (POST) y agrega un servicio GET /elementos/{id}.
//  3. Protege el map con el Mutex en cada handler.
//  4. Escribe en main_test.go una prueba por servicio con httptest.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

type Elemento struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
}

type Almacen struct {
	mu        sync.Mutex
	elementos map[int]Elemento
}

func (a *Almacen) listar(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	lista := []Elemento{}
	for _, e := range a.elementos {
		lista = append(lista, e)
	}
	a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func (a *Almacen) crear(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "por implementar", http.StatusNotImplemented)
}

func (a *Almacen) rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /elementos", a.listar)
	mux.HandleFunc("POST /elementos", a.crear)
	return mux
}

func main() {
	a := &Almacen{elementos: map[int]Elemento{1: {ID: 1, Nombre: "ejemplo"}}}
	log.Println("Escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", a.rutas()))
}
