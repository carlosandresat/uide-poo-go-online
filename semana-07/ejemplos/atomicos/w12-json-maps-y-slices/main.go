// w12 · json.Marshal también convierte maps y slices (no solo structs).
// Ejecuta:  go run ./w12-json-maps-y-slices
// Observa: un map se vuelve un objeto (las claves salen ordenadas) y un slice,
// un arreglo. MarshalIndent lo deja legible.
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	precios := map[string]int{"Poción": 15, "Éter": 30, "Espada larga": 80}
	bolsa := []string{"Poción", "Poción", "Éter"}

	a, _ := json.Marshal(precios) // con un map de string a int no puede fallar
	b, _ := json.Marshal(bolsa)
	fmt.Println(string(a))
	fmt.Println(string(b))

	c, err := json.MarshalIndent(map[string]any{"monedas": 85, "bolsa": bolsa}, "", "  ")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(string(c))
}
