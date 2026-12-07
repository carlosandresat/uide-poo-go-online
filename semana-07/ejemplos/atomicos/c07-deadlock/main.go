// c07 · Deadlock: todas las goroutines esperan y ninguna puede avanzar.
// Ejecuta:  go run ./c07-deadlock
// Observa: «fatal error: all goroutines are asleep - deadlock!».
// main envía a un canal sin búfer y no hay ninguna otra goroutine que reciba.
package main

import "fmt"

func main() {
	ch := make(chan int)
	fmt.Println("antes de enviar")
	ch <- 3 // nadie recibe nunca
	fmt.Println("esta línea no se imprime")
}
