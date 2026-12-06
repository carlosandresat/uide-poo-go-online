// Reto 1: predice qué imprime y luego compruébalo con go run main.go
package main

import "fmt"

func cuadrados(nums []int, salida chan<- int) {
	for _, n := range nums {
		salida <- n * n
	}
	close(salida)
}

func main() {
	ch := make(chan int)
	go cuadrados([]int{2, 3, 4}, ch)
	suma := 0
	for v := range ch {
		suma += v
	}
	fmt.Println(suma)
}
