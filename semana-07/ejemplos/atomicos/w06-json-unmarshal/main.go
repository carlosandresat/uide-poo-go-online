// w06 · json.Unmarshal: qué pasa con claves de más, mayúsculas y tipos equivocados.
// Ejecuta:  go run ./w06-json-unmarshal
// Observa: una clave desconocida se ignora sin error; al leer no importan las
// mayúsculas; texto donde va un int y JSON mal escrito sí devuelven error.
package main

import (
	"encoding/json"
	"fmt"
)

type Personaje struct {
	Nombre  string `json:"nombre"`
	VidaMax int    `json:"vidaMax"`
}

func main() {
	entradas := []string{
		`{"nombre": "Morgana", "vidaMax": 70}`,
		`{"nombre": "Morgana", "nivel": 3}`,
		`{"NOMBRE": "Morgana", "VIDAMAX": 70}`,
		`{"nombre": "Morgana", "vidaMax": "setenta"}`,
		`{"nombre": "Morgana",}`,
	}
	for _, e := range entradas {
		var p Personaje
		err := json.Unmarshal([]byte(e), &p) // &p: necesita un puntero para llenarlo
		fmt.Printf("%-45s → %+v  error: %v\n", e, p, err)
	}
}
