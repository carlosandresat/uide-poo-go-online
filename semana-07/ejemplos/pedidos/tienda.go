package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Pedido viaja como JSON. Las etiquetas son opcionales: sirven para elegir el nombre
// de cada clave; omitempty omite el campo si está vacío.
type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Total   float64 `json:"total"`
	Nota    string  `json:"nota,omitempty"`
}

// Tienda guarda los pedidos en memoria. Cada solicitud corre en su propia goroutine,
// así que el map y el contador se protegen con un Mutex.
type Tienda struct {
	mu        sync.Mutex
	pedidos   map[int]Pedido
	siguiente int
}

func NewTienda() *Tienda {
	return &Tienda{pedidos: make(map[int]Pedido), siguiente: 1}
}

// Rutas usa el enrutador estándar (Go 1.22 o posterior): método y comodín en el patrón.
func (t *Tienda) Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /pedidos", t.listar)
	mux.HandleFunc("POST /pedidos", t.crear)
	mux.HandleFunc("GET /pedidos/{id}", t.obtener)
	mux.HandleFunc("DELETE /pedidos/{id}", t.eliminar)
	return mux
}

func responderJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(v)
}

func (t *Tienda) listar(w http.ResponseWriter, r *http.Request) {
	cliente := r.URL.Query().Get("cliente") // parámetro opcional: /pedidos?cliente=Ana
	t.mu.Lock()
	lista := []Pedido{}
	for id := 1; id < t.siguiente; id++ {
		if p, ok := t.pedidos[id]; ok && (cliente == "" || p.Cliente == cliente) {
			lista = append(lista, p)
		}
	}
	t.mu.Unlock()
	responderJSON(w, http.StatusOK, lista)
}

func (t *Tienda) crear(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}
	if p.Cliente == "" || p.Total <= 0 {
		http.Error(w, "faltan datos", http.StatusBadRequest)
		return
	}
	t.mu.Lock()
	p.ID = t.siguiente
	t.siguiente++
	t.pedidos[p.ID] = p
	t.mu.Unlock()
	responderJSON(w, http.StatusCreated, p)
}

func (t *Tienda) buscar(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func (t *Tienda) obtener(w http.ResponseWriter, r *http.Request) {
	id, ok := t.buscar(w, r)
	if !ok {
		return
	}
	t.mu.Lock()
	p, existe := t.pedidos[id]
	t.mu.Unlock()
	if !existe {
		http.Error(w, "pedido no encontrado", http.StatusNotFound)
		return
	}
	responderJSON(w, http.StatusOK, p)
}

func (t *Tienda) eliminar(w http.ResponseWriter, r *http.Request) {
	id, ok := t.buscar(w, r)
	if !ok {
		return
	}
	t.mu.Lock()
	_, existe := t.pedidos[id]
	delete(t.pedidos, id)
	t.mu.Unlock()
	if !existe {
		http.Error(w, "pedido no encontrado", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
