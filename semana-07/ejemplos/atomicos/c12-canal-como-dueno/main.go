// c12 · Comunicar en lugar de compartir: una sola goroutine es dueña del dato.
// Ejecuta:  go run ./c12-canal-como-dueno
// Observa: siempre 100000 y sin Mutex. Las 100 goroutines solo ENVÍAN; la única
// que suma es main, así que nadie comparte la variable.
package main

import (
	"fmt"
	"sync"
)

func main() {
	sumas := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				sumas <- 1
			}
		}()
	}
	go func() { wg.Wait(); close(sumas) }() // cuando terminen todas, se cierra

	visitas := 0
	for s := range sumas { // la única goroutine que toca visitas
		visitas += s
	}
	fmt.Println("visitas:", visitas)
}
