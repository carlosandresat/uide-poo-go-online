// Paquete api: la pollería como servicio web con JSON.
//
//	GET    /menu                      200  productos y precios
//	POST   /pedidos                   201  nuevo pedido; responde el turno · 400 · 404 · 409
//	GET    /pedidos?estado=listo      200  pedidos (filtro opcional)
//	GET    /pedidos/{turno}           200  un pedido · 404
//	POST   /pedidos/{turno}/productos 200  agregar productos · 400 · 404 · 409
//	PUT    /pedidos/{turno}/estado    200  listo o entregado · 400 · 404 · 409
//	DELETE /pedidos/{turno}           204  cancelar un pendiente · 404 · 409
//	GET    /pantalla                  200  turnos listos y en preparación
//	GET    /resumen                   200  ventas del día
//
// Los handlers solo traducen: leen el JSON, llaman a local.Local (que tiene el
// Mutex) y responden. Cada solicitud corre en su propia goroutine.
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"pollos/local"
	"pollos/menu"
	"pollos/pedido"
)

type API struct {
	menu  *menu.Menu
	local *local.Local
}

func New(m *menu.Menu, l *local.Local) *API { return &API{menu: m, local: l} }

// Rutas registra los 9 servicios (Go 1.22+: método y comodín en el patrón).
func (a *API) Rutas() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /menu", a.verMenu)
	mux.HandleFunc("POST /pedidos", a.crear)
	mux.HandleFunc("GET /pedidos", a.listar)
	mux.HandleFunc("GET /pedidos/{turno}", a.ver)
	mux.HandleFunc("POST /pedidos/{turno}/productos", a.agregar)
	mux.HandleFunc("PUT /pedidos/{turno}/estado", a.cambiarEstado)
	mux.HandleFunc("DELETE /pedidos/{turno}", a.cancelar)
	mux.HandleFunc("GET /pantalla", a.pantalla)
	mux.HandleFunc("GET /resumen", a.resumen)
	return mux
}

// turno lee el comodín {turno}: "07" o "7" → 7.
func turno(r *http.Request) (int, error) {
	n, err := strconv.Atoi(r.PathValue("turno"))
	if err != nil || n < 0 || n >= local.Turnos {
		return 0, fmt.Errorf("turno %q: debe ser un número de 00 a 99", r.PathValue("turno"))
	}
	return n, nil
}

func leer(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	return nil
}

func (a *API) verMenu(w http.ResponseWriter, r *http.Request) {
	lista := []ProductoJSON{}
	for _, p := range a.menu.Productos() {
		lista = append(lista, productoJSON(p))
	}
	responder(w, http.StatusOK, lista)
}

func (a *API) crear(w http.ResponseWriter, r *http.Request) {
	var datos nuevoPedido
	if err := leer(r, &datos); err != nil {
		responderError(w, err)
		return
	}
	v, err := a.local.Crear(datos.Cliente, items(datos.Productos))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusCreated, pedidoJSON(v))
}

func (a *API) listar(w http.ResponseWriter, r *http.Request) {
	lista := []PedidoJSON{}
	for _, v := range a.local.Listar(r.URL.Query().Get("estado")) {
		lista = append(lista, pedidoJSON(v))
	}
	responder(w, http.StatusOK, lista)
}

func (a *API) ver(w http.ResponseWriter, r *http.Request) {
	n, err := turno(r)
	if err != nil {
		responderError(w, err)
		return
	}
	v, err := a.local.Ver(n)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, pedidoJSON(v))
}

func (a *API) agregar(w http.ResponseWriter, r *http.Request) {
	n, err := turno(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var lista []itemJSON
	if err := leer(r, &lista); err != nil {
		responderError(w, err)
		return
	}
	v, err := a.local.AgregarItems(n, items(lista))
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, pedidoJSON(v))
}

func (a *API) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	n, err := turno(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos cambioEstado
	if err := leer(r, &datos); err != nil {
		responderError(w, err)
		return
	}
	nuevo, err := pedido.EstadoDesde(datos.Estado)
	if err != nil {
		responderError(w, err)
		return
	}
	v, err := a.local.CambiarEstado(n, nuevo)
	if err != nil {
		responderError(w, err)
		return
	}
	responder(w, http.StatusOK, pedidoJSON(v))
}

func (a *API) cancelar(w http.ResponseWriter, r *http.Request) {
	n, err := turno(r)
	if err != nil {
		responderError(w, err)
		return
	}
	if err := a.local.Cancelar(n); err != nil {
		responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) pantalla(w http.ResponseWriter, r *http.Request) {
	p := PantallaJSON{Listos: []string{}, EnPreparar: []string{}}
	// Una sola lectura (un solo Lock): las dos listas salen del mismo instante.
	for _, v := range a.local.Listar("") {
		switch v.Estado {
		case "listo":
			p.Listos = append(p.Listos, v.Turno)
		case "pendiente":
			p.EnPreparar = append(p.EnPreparar, v.Turno)
		}
	}
	responder(w, http.StatusOK, p)
}

func (a *API) resumen(w http.ResponseWriter, r *http.Request) {
	res := a.local.Resumen()
	responder(w, http.StatusOK, ResumenJSON{res.Entregados, dolares(res.Vendido), res.Unidades})
}
