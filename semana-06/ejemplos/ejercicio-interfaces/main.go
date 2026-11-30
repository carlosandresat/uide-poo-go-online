// Ejercicio de la semana 6 (salas y grabación): la interfaz de TU sistema.
// Ejecutar: go run main.go
package main

import "fmt"

// Elemento es un ejemplo. Cámbialo por un comportamiento común de tu sistema
// (por ejemplo: Contenido con Duracion(), Pago con Cobrar(), Envio con Costo()).
type Elemento interface {
	Descripcion() string
}

// Ejemplo implementa Elemento sin declararlo. Escribe dos tipos tuyos que lo hagan.
type Ejemplo struct{ nombre string }

func (e Ejemplo) Descripcion() string { return "ejemplo: " + e.nombre }

// mostrar recibe la interfaz y funciona con cualquier tipo que la implemente.
func mostrar(e Elemento) {
	fmt.Println(e.Descripcion())
}

func main() {
	// Crea un slice de la interfaz con valores de tus dos tipos, recórrelo y llama a mostrar.
	mostrar(Ejemplo{nombre: "uno"})
}
