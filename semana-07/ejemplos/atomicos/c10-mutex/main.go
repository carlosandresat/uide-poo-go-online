// c10 · sync.Mutex: una goroutine a la vez en la sección crítica.
// Ejecuta varias veces:  go run ./c10-mutex
// Observa: siempre 100000. Las demás goroutines esperan en Lock() hasta el Unlock().
package main

import (
	"fmt"
	"sync"
)

func main() {
	visitas := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				visitas++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Println("visitas:", visitas)
}
