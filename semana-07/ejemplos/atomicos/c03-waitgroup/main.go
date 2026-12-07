// c03 · sync.WaitGroup: esperar a que terminen varias goroutines.
// Ejecuta:  go run ./c03-waitgroup
// Observa: Add(1) antes de cada go, defer Done() adentro, Wait() en main.
// La misma WaitGroup sirve para una segunda ronda: se puede reutilizar.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for ronda := 1; ronda <= 2; ronda++ {
		for i := 1; i <= 3; i++ {
			wg.Add(1) // antes del go
			go func() {
				defer wg.Done() // al terminar, pase lo que pase
				time.Sleep(time.Duration(i*100) * time.Millisecond)
				fmt.Printf("ronda %d: terminó la tarea %d\n", ronda, i)
			}()
		}
		wg.Wait() // espera a las tres
		fmt.Printf("ronda %d completa\n", ronda)
	}
}
