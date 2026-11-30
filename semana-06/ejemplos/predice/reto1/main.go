// Reto 1: predice qué imprime y luego compruébalo con go run main.go
package main

import "fmt"

type Envio interface{ Costo(km float64) float64 }

type Moto struct{}
type Camion struct{ base float64 }

func (Moto) Costo(km float64) float64     { return km * 0.5 }
func (c Camion) Costo(km float64) float64 { return c.base + km }

func total(envios []Envio, km float64) float64 {
	suma := 0.0
	for _, e := range envios {
		suma += e.Costo(km)
	}
	return suma
}

func main() {
	fmt.Println(total([]Envio{Moto{}, Camion{base: 20}, Moto{}}, 10))
}
