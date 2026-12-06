// Pregunta del Forms de la semana 7. Ejecutar: go run main.go
package main

import "fmt"

func main() {
	ch := make(chan string, 3)
	ch <- "x"
	ch <- "y"
	close(ch)
	for v := range ch {
		fmt.Print(v)
	}
	fmt.Println(len(ch))
}
