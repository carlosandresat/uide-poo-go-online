package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"pollos/local"
	"pollos/menu"
	"pollos/pedido"
)

// Structs de transporte. Las entidades tienen sus campos en minúscula
// (encapsulación), así que json.Marshal no los vería: estos structs, con
// etiquetas, definen exactamente qué viaja en el JSON.

type ProductoJSON struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
}

type LineaJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Cantidad int     `json:"cantidad"`
	Subtotal float64 `json:"subtotal"`
}

type PedidoJSON struct {
	Turno     string      `json:"turno"`
	Cliente   string      `json:"cliente"`
	Estado    string      `json:"estado"`
	Productos []LineaJSON `json:"productos"`
	Total     float64     `json:"total"`
}

type PantallaJSON struct {
	Listos     []string `json:"listos"`     // turnos para retirar
	EnPreparar []string `json:"enPreparar"` // turnos pendientes
}

type ResumenJSON struct {
	Entregados int            `json:"entregados"`
	Vendido    float64        `json:"vendido"`
	Unidades   map[string]int `json:"unidades"`
}

// Lo que llega en las solicitudes.
type itemJSON struct {
	Codigo   string `json:"codigo"`
	Cantidad int    `json:"cantidad"`
}

type nuevoPedido struct {
	Cliente   string     `json:"cliente"`
	Productos []itemJSON `json:"productos"`
}

type cambioEstado struct {
	Estado string `json:"estado"`
}

func dolares(centavos int) float64 { return float64(centavos) / 100 }

func productoJSON(p menu.Producto) ProductoJSON {
	return ProductoJSON{p.Codigo(), p.Nombre(), p.Categoria().String(), dolares(p.Precio())}
}

func pedidoJSON(v local.Vista) PedidoJSON {
	pj := PedidoJSON{Turno: v.Turno, Cliente: v.Cliente, Estado: v.Estado, Total: dolares(v.Total), Productos: []LineaJSON{}}
	for _, l := range v.Lineas {
		pj.Productos = append(pj.Productos, LineaJSON{l.Producto.Codigo(), l.Producto.Nombre(), l.Cantidad, dolares(l.Subtotal())})
	}
	return pj
}

func items(lista []itemJSON) []local.Item {
	res := make([]local.Item, len(lista))
	for i, it := range lista {
		res[i] = local.Item{Codigo: it.Codigo, Cantidad: it.Cantidad}
	}
	return res
}

// responder escribe el código de estado y el cuerpo en JSON (en ese orden).
func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(v)
}

// responderError traduce cada error de las reglas a un código HTTP con errors.Is.
func responderError(w http.ResponseWriter, err error) {
	codigo := http.StatusBadRequest // 400: datos inválidos
	switch {
	case errors.Is(err, local.ErrPedidoInexistente), errors.Is(err, menu.ErrProductoInexistente):
		codigo = http.StatusNotFound // 404
	case errors.Is(err, local.ErrSinTurnos), errors.Is(err, pedido.ErrPedidoCerrado), errors.Is(err, pedido.ErrTransicion):
		codigo = http.StatusConflict // 409: choca con el estado actual
	}
	responder(w, codigo, map[string]string{"error": err.Error()})
}
