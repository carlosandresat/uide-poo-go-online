// w09 · Probar contra un servidor de prueba real: httptest.NewServer + http.Get.
// Ejecuta las pruebas:  go test -v ./w09-prueba-servidor
// Observa: NewServer abre un puerto libre en 127.0.0.1 y la prueba usa el mismo
// cliente HTTP que usarías contra cualquier sitio. Al leer el cuerpo se usa
// io.ReadAll (ioutil.ReadAll está obsoleto).
package tienda

import (
	"fmt"
	"net/http"
)

// Rutas arma el enrutador con una sola ruta de estado.
func Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /estado", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "abierta")
	})
	return mux
}
