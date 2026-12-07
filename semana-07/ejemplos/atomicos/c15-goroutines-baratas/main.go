// c15 · Las goroutines son baratas: 100 000 a la vez.
// Ejecuta:  go run ./c15-goroutines-baratas
// Observa: cuánta pila usa cada goroutine (8 KB en Windows, 2 KB en Linux al
// empezar) y cuántos hilos del sistema hay para todas (GOMAXPROCS).
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	const n = 100_000
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)

	listo := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-listo }() // todas quedan esperando
	}
	runtime.ReadMemStats(&despues)
	pila := despues.StackInuse - antes.StackInuse
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
	fmt.Printf("pila total: %.0f MB · por goroutine: %.1f KB\n", float64(pila)/1e6, float64(pila)/n/1024)
	fmt.Println("hilos que las ejecutan (GOMAXPROCS):", runtime.GOMAXPROCS(0))
	close(listo)
	wg.Wait()
}
