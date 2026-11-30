// Pregunta del Forms de la semana 6. Ejecutar: go run main.go
// Spoiler: no compila. Lee el mensaje del compilador y corrígelo con un solo carácter.
package main

import "fmt"

type Pago interface {
	Cobrar(monto float64) string
}

type Tarjeta struct{}

func (t *Tarjeta) Cobrar(monto float64) string {
	return fmt.Sprintf("tarjeta: %.2f", monto)
}

func main() {
	var p Pago = Tarjeta{}
	fmt.Println(p.Cobrar(10))
}
