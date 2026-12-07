// c09 · Condición de carrera: muchas goroutines cambian el mismo dato sin coordinarse.
// Ejecuta varias veces:  go run ./c09-carrera
// Observa: casi nunca da 100000, y cambia en cada ejecución. visitas++ es leer,
// sumar y escribir: si dos goroutines leen el mismo valor, una suma se pierde.
// (go run -race lo detecta, pero en Windows necesita un compilador de C.)
package main

import (
	"fmt"
	"sync"
)

func main() {
	visitas := 0
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ { // 100 goroutines
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ { // cada una suma 1000 veces
				visitas++ // sin protección
			}
		}()
	}
	wg.Wait()
	fmt.Println("visitas:", visitas, "(esperaba 100000)")
}
