// Reto 2: predice qué imprime y luego compruébalo con go run main.go
package main

import "fmt"

type Abridor interface{ Abrir() string }
type Cerrador interface{ Cerrar() string }

// Puerta incrusta dos interfaces: pide Abrir y Cerrar.
type Puerta interface {
	Abridor
	Cerrador
}

type Garaje struct{}

func (Garaje) Abrir() string  { return "arriba" }
func (Garaje) Cerrar() string { return "abajo" }

func operar(p Puerta) string { return p.Abrir() + "/" + p.Cerrar() }

func main() {
	var a Abridor = Garaje{}
	fmt.Println(a.Abrir(), operar(Garaje{}))
}
