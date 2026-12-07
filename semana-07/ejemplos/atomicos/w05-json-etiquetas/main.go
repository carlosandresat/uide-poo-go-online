// w05 · json.Marshal: etiquetas, omitempty y campos en minúscula.
// Ejecuta:  go run ./w05-json-etiquetas
// Observa:
//   - La etiqueta elige el nombre de la clave ("nombre").
//   - Sin etiqueta, la clave es el nombre del campo ("Clase"): las etiquetas son opcionales.
//   - omitempty quita un campo vacío (el guerrero no tiene hechizos).
//   - mp, en minúscula, nunca aparece.
package main

import (
	"encoding/json"
	"fmt"
)

type Personaje struct {
	Nombre   string   `json:"nombre"`
	VidaMax  int      `json:"vidaMax"`
	Clase    string   // sin etiqueta
	Hechizos []string `json:"hechizos,omitempty"`
	mp       int      // no exportado
}

func main() {
	for _, p := range []Personaje{
		{Nombre: "Aldric", VidaMax: 120, Clase: "Guerrero", mp: 0},
		{Nombre: "Lumen", VidaMax: 80, Clase: "Mago blanco", Hechizos: []string{"Cura", "Destello"}, mp: 40},
	} {
		datos, err := json.Marshal(p)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(string(datos))
	}
}
