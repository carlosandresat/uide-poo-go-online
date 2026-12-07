// c17 · Si vienes de Java: cada vuelta del for tiene su propia variable (Go 1.22+).
// Ejecuta:  go run ./c17-variable-del-bucle
// Observa: aparecen 0, 1, 2, 3 y 4 (en cualquier orden). Antes de Go 1.22 todas
// las goroutines compartían la misma i y era común ver 5 5 5 5 5.
// El go.mod de esta carpeta dice «go 1.22»; con «go 1.21» verías el error viejo.
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Print(i, " ")
		}()
	}
	wg.Wait()
	fmt.Println()
}
