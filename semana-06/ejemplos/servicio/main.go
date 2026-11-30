// Arranque técnico de la Evaluación en Contacto con el Docente: un servicio web mínimo.
// Ejecutar desde esta carpeta: go run .   y probar en otra terminal:
//
//	curl http://localhost:8080/productos
//	curl -X POST -d "{\"nombre\":\"Lápiz\",\"precio\":0.5}" http://localhost:8080/productos
//
// Pruebas: go test   (y go test -race para buscar condiciones de carrera)
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

// Producto se serializa a JSON. Solo los campos exportados (mayúscula) aparecen en el JSON;
// las etiquetas `json:"…"` eligen el nombre de cada campo.
type Producto struct {
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
}

// Catalogo guarda los productos en memoria. Cada solicitud HTTP corre en su propia goroutine,
// así que el slice compartido se protege con un sync.Mutex (se profundiza en la semana 7).
type Catalogo struct {
	mu        sync.Mutex
	productos []Producto
}

func (c *Catalogo) manejar(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.mu.Lock()
		lista := append([]Producto{}, c.productos...)
		c.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(lista)
	case http.MethodPost:
		var p Producto
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.Nombre == "" {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
		c.mu.Lock()
		c.productos = append(c.productos, p)
		c.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	default:
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
	}
}

func main() {
	c := &Catalogo{}
	http.HandleFunc("/productos", c.manejar)
	log.Println("Escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
