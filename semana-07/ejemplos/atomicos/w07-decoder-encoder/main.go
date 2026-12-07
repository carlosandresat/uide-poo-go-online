// w07 · En un servicio: json.NewDecoder lee el cuerpo y json.NewEncoder escribe la respuesta.
// Ejecuta:  go run ./w07-decoder-encoder
// Observa: un JSON válido da 201 con la respuesta en JSON; uno inválido, 400.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type pedidoCompra struct {
	Producto string `json:"producto"`
	Cantidad int    `json:"cantidad"`
}

func comprar(w http.ResponseWriter, r *http.Request) {
	var p pedidoCompra
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"compraste": p.Producto, "unidades": p.Cantidad})
}

func main() {
	for _, cuerpo := range []string{`{"producto": "Éter", "cantidad": 2}`, `{"cantidad": "dos"}`} {
		rec := httptest.NewRecorder()
		comprar(rec, httptest.NewRequest("POST", "/compras", strings.NewReader(cuerpo)))
		fmt.Printf("%-38s → %d %s", cuerpo, rec.Code, rec.Body.String())
	}
}
