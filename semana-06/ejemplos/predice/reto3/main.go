// Reto 3: predice qué imprime y luego compruébalo con go run main.go
package main

import "fmt"

type Medible interface{ Medida() float64 }
type Etiquetado interface{ Etiqueta() string }

type Caja struct{ lado float64 }

func (c Caja) Medida() float64 { return c.lado * c.lado * c.lado }

func main() {
	var m Medible = Caja{lado: 2}
	_, ok := m.(Etiquetado)
	c, ok2 := m.(Caja)
	fmt.Println(m.Medida(), ok, ok2, c.lado)
}
