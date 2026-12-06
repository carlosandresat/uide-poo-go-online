package servidor

import (
	"encoding/json"
	"errors"
	"net/http"

	"rpg/combate"
	"rpg/equipo"
	"rpg/grupo"
	"rpg/personaje"
	"rpg/simulacion"
	"rpg/tienda"
)

// Semana 7: por qué hacen falta estos structs.
//
// json.Marshal solo convierte los campos EXPORTADOS (en mayúscula). Desde la
// semana 5, Personaje, Grupo y Arma tienen todos sus campos en minúscula para
// protegerlos, así que json.Marshal(g) devuelve {} (compruébalo en
// servidor_test.go, TestCamposNoExportados).
//
// La solución no es exportar los campos (se perdería la encapsulación), sino
// armar structs de transporte con lo que se quiere mostrar, leído con los
// getters. Las etiquetas `json:"..."` eligen el nombre de cada clave; son
// opcionales: sin ellas, la clave sería el nombre del campo («VidaMax»).

// PersonajeJSON es lo que el servicio muestra de un personaje.
type PersonajeJSON struct {
	Numero   int           `json:"numero"`
	Nombre   string        `json:"nombre"`
	Clase    string        `json:"clase"`
	Vida     int           `json:"vida"`
	VidaMax  int           `json:"vidaMax"`
	MP       int           `json:"mp"`
	MPMax    int           `json:"mpMax"`
	Ataque   int           `json:"ataque"`
	Magia    int           `json:"magia"`
	Defensa  int           `json:"defensa"`
	Arma     string        `json:"arma"`
	Hechizos []HechizoJSON `json:"hechizos,omitempty"` // omitempty: el guerrero no tiene la clave
}

type HechizoJSON struct {
	Numero int    `json:"numero"`
	Nombre string `json:"nombre"`
	Costo  int    `json:"costo"`
}

// ArticuloJSON sirve para el catálogo, el inventario y la bolsa.
type ArticuloJSON struct {
	Numero      int    `json:"numero"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"` // "arma" o "objeto"
	Precio      int    `json:"precio"`
	Descripcion string `json:"descripcion"`
}

type GrupoJSON struct {
	Monedas    int             `json:"monedas"`
	Miembros   []PersonajeJSON `json:"miembros"`
	Inventario []ArticuloJSON  `json:"inventario"`
	Bolsa      []ArticuloJSON  `json:"bolsa"`
}

type EnemigoJSON struct {
	Numero  int    `json:"numero"`
	Nombre  string `json:"nombre"`
	Vida    int    `json:"vida"`
	VidaMax int    `json:"vidaMax"`
}

type CombateJSON struct {
	Ronda    int             `json:"ronda"`
	TurnoDe  string          `json:"turnoDe,omitempty"`
	Enemigos []EnemigoJSON   `json:"enemigos"`
	Grupo    []PersonajeJSON `json:"grupo"`
}

// ResultadoAccion: lo que pasó con una acción y cómo quedó el combate.
type ResultadoAccion struct {
	Registro  []string     `json:"registro"`
	Combate   *CombateJSON `json:"combate,omitempty"` // nil cuando terminó
	Terminado bool         `json:"terminado"`
	Victoria  bool         `json:"victoria"`
	Monedas   int          `json:"monedas"`
}

// Lo que llega en el cuerpo de las solicitudes. Los números empiezan en 1,
// como en los menús de la consola.
type (
	pedidoCompra struct {
		Producto int `json:"producto"`
	}
	pedidoVenta struct {
		Inventario int `json:"inventario"`
	}
	pedidoAccion struct {
		Accion   string `json:"accion"` // atacar, magia, objeto, defender o auto
		Objetivo int    `json:"objetivo"`
		Hechizo  int    `json:"hechizo"`
		Objeto   int    `json:"objeto"`
	}
)

// --- De los tipos del juego a los structs JSON (con los getters) ---

func personajeJSON(i int, p *personaje.Personaje) PersonajeJSON {
	pj := PersonajeJSON{
		Numero: i + 1, Nombre: p.Nombre(), Clase: p.Clase().Nombre(),
		Vida: p.Vida(), VidaMax: p.VidaMax(), MP: p.MP(), MPMax: p.MPMax(),
		Ataque: p.Ataque(), Magia: p.Magia(), Defensa: p.Defensa(), Arma: p.Arma().Nombre(),
	}
	for h, hz := range p.Hechizos() {
		pj.Hechizos = append(pj.Hechizos, HechizoJSON{Numero: h + 1, Nombre: hz.Nombre, Costo: hz.Costo})
	}
	return pj
}

func articuloJSON(i int, a tienda.Articulo) ArticuloJSON {
	tipo := "objeto"
	if _, esArma := a.(equipo.Arma); esArma { // semana 6: aserción con «coma ok»
		tipo = "arma"
	}
	return ArticuloJSON{Numero: i + 1, Nombre: a.Nombre(), Tipo: tipo, Precio: a.Precio(), Descripcion: a.Descripcion()}
}

func grupoJSON(g *grupo.Grupo) GrupoJSON {
	gj := GrupoJSON{Monedas: g.Monedas(), Inventario: []ArticuloJSON{}, Bolsa: []ArticuloJSON{}}
	for i, p := range g.Miembros() {
		gj.Miembros = append(gj.Miembros, personajeJSON(i, p))
	}
	for i, a := range g.Inventario() {
		gj.Inventario = append(gj.Inventario, articuloJSON(i, a))
	}
	for i, o := range g.Objetos() {
		gj.Bolsa = append(gj.Bolsa, articuloJSON(i, o))
	}
	return gj
}

func combateJSON(c *combate.Combate, g *grupo.Grupo, turnoDe *personaje.Personaje) *CombateJSON {
	cj := &CombateJSON{Ronda: c.Ronda()}
	if turnoDe != nil {
		cj.TurnoDe = turnoDe.Nombre()
	}
	for i, e := range c.Enemigos() {
		cj.Enemigos = append(cj.Enemigos, EnemigoJSON{Numero: i + 1, Nombre: e.Nombre(), Vida: e.Vida(), VidaMax: e.VidaMax()})
	}
	for i, p := range g.Miembros() {
		cj.Grupo = append(cj.Grupo, personajeJSON(i, p))
	}
	return cj
}

// --- Responder ---

// responderJSON escribe el código de estado y el cuerpo en JSON.
// El orden importa: primero el encabezado, después WriteHeader y al final el
// cuerpo. Si se escribe el cuerpo antes, el código queda en 200.
func responderJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(v)
}

// responderError elige el código de estado según el error.
// Semana 5 + 7: errors.Is reconoce el error aunque venga envuelto con %w desde
// otro paquete, y cada tipo de error se traduce a su código HTTP.
func responderError(w http.ResponseWriter, err error) {
	codigo := http.StatusBadRequest // 400: la solicitud tiene algo mal
	switch {
	case errors.Is(err, grupo.ErrIndiceInvalido),
		errors.Is(err, tienda.ErrProductoInexistente),
		errors.Is(err, ErrSinCombate):
		codigo = http.StatusNotFound // 404: eso no existe
	case errors.Is(err, grupo.ErrMonedasInsuficientes),
		errors.Is(err, ErrCombateEnCurso):
		codigo = http.StatusConflict // 409: choca con el estado actual del juego
	case errors.Is(err, simulacion.ErrEnemigoDesconocido),
		errors.Is(err, simulacion.ErrCantidadInvalida),
		errors.Is(err, simulacion.ErrEstrategiaDesconocida),
		errors.Is(err, ErrJSONInvalido):
		codigo = http.StatusBadRequest
	}
	responderJSON(w, codigo, map[string]string{"error": err.Error()})
}
