// c05 · Canal con búfer: el envío solo espera si está lleno. Sale en orden FIFO.
// Ejecuta:  go run ./c05-canal-con-bufer
// Observa: se envían dos valores sin que nadie reciba; len y cap; salen en el
// orden en que entraron. Si descomentas el tercer envío, main se bloquea (deadlock).
package main

import "fmt"

func main() {
	ch := make(chan string, 2) // capacidad fija: 2
	ch <- "espada"
	ch <- "escudo"
	fmt.Println("len:", len(ch), "cap:", cap(ch))
	// ch <- "poción" // búfer lleno y nadie recibe: fatal error, deadlock

	fmt.Println(<-ch) // espada (el primero que entró)
	fmt.Println(<-ch) // escudo
	fmt.Println("len:", len(ch))
}
