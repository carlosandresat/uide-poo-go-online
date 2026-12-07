// c08 · Lo que SÍ produce panic con canales: enviar a uno cerrado o cerrarlo dos veces.
// Ejecuta:  go run ./c08-panic-canal-cerrado
// Observa los dos mensajes de panic (recover los atrapa para mostrar ambos).
package main

import "fmt"

func intentar(nombre string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s → panic: %v\n", nombre, r)
		}
	}()
	f()
}

func main() {
	ch := make(chan int, 1)
	close(ch)
	intentar("enviar a un canal cerrado", func() { ch <- 1 })
	intentar("cerrar un canal ya cerrado", func() { close(ch) })
	v, ok := <-ch // recibir NO produce panic
	fmt.Println("recibir de un canal cerrado:", v, ok)
}
