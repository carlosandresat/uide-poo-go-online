// c16 · atomic.Value: guardar y leer un valor completo de forma atómica.
// Ejecuta:  go run ./c16-atomic-value
// Observa: una goroutine reemplaza la configuración y otras la leen sin Mutex.
// Cada lectura ve una configuración entera (la vieja o la nueva), nunca una mezcla.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Config struct {
	Dificultad string
	Enemigos   int
}

func main() {
	var actual atomic.Value
	actual.Store(Config{"normal", 2})

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := actual.Load().(Config) // aserción de tipo (semana 6)
			fmt.Printf("lectora %d ve %+v\n", i, c)
		}()
	}
	actual.Store(Config{"difícil", 3}) // reemplazo completo
	wg.Wait()
	fmt.Printf("al final: %+v\n", actual.Load().(Config))
}
