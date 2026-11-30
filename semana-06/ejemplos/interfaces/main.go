// Más sobre interfaces: vacía, aserción de tipo, incrustación y receptores. Ejecutar: go run main.go
package main

import "fmt"

type Lector interface{ Leer() string }
type Escritor interface{ Escribir(s string) }

// LectorEscritor incrusta dos interfaces: pide los métodos de ambas.
type LectorEscritor interface {
	Lector
	Escritor
}

type Nota struct{ texto string }

func (n *Nota) Leer() string      { return n.texto }
func (n *Nota) Escribir(s string) { n.texto += s }

// describir recibe una interfaz vacía (any): acepta cualquier tipo.
func describir(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("entero %d", x)
	case string:
		return fmt.Sprintf("texto %q", x)
	default:
		return fmt.Sprintf("otro tipo: %T", x)
	}
}

func main() {
	var le LectorEscritor = &Nota{texto: "hola"} // con receptor puntero, se asigna &Nota
	le.Escribir(", mundo")
	fmt.Println(le.Leer())

	// var mal LectorEscritor = Nota{} // no compila: los métodos son de *Nota, no de Nota

	var l Lector = le              // un LectorEscritor también es un Lector
	if e, ok := l.(Escritor); ok { // aserción con «coma ok»: ¿también es Escritor?
		e.Escribir("!")
	}
	fmt.Println(l.Leer())

	fmt.Println(describir(42), describir("go"), describir(3.5))
}
