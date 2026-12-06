// Reto 2: ¿qué pasa al ejecutarlo? Predice y compruébalo con go run main.go
package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 7
	fmt.Println(<-ch)
}
