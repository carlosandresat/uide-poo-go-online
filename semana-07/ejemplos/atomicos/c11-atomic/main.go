// c11 · sync/atomic: la operación completa ocurre de una vez, sin candados.
// Ejecuta:  go run ./c11-atomic
// Observa: siempre 100000. Sirve para contadores y banderas simples.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var visitas atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				visitas.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("visitas:", visitas.Load())
}
