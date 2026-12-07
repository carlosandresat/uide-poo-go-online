// c02 · Si main termina, el programa termina, aunque haya goroutines trabajando.
// Ejecuta varias veces:  go run ./c02-main-no-espera
// Observa: casi siempre solo aparece «fin de main». Las goroutines se lanzaron,
// pero nadie las esperó. La solución es c03 (WaitGroup).
package main

import "fmt"

func main() {
	for i := 1; i <= 3; i++ {
		go fmt.Println("trabajo", i)
	}
	fmt.Println("fin de main")
}
