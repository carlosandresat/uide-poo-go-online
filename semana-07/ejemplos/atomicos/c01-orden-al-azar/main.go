// c01 · Las goroutines no tienen un orden fijo.
// Ejecuta VARIAS veces:  go run ./c01-orden-al-azar
// Observa: el orden de las líneas cambia de una ejecución a otra. Lo decide el
// planificador de Go, no el orden en que escribiste los go.
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("goroutine", i)
		}()
	}
	wg.Wait()
}
