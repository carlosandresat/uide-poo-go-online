// w08 · Probar un handler con httptest.NewRecorder (sin red).
// Ejecuta las pruebas:  go test -v ./w08-prueba-recorder
// Observa: la prueba llama al enrutador directo y revisa el código y el cuerpo.
// Para verla fallar, cambia StatusOK por StatusCreated en catalogo y vuelve a ejecutar.
package tienda

import (
	"encoding/json"
	"net/http"
)

func catalogo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode([]string{"Poción", "Éter"})
}

// Rutas arma el enrutador de la tienda.
func Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalogo", catalogo)
	return mux
}
