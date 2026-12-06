// Goroutines, canales y WaitGroup. Ejecutar: go run main.go
package main

import (
	"fmt"
	"sync"
	"time"
)

func preparar(pedido int, listos chan<- string) {
	time.Sleep(time.Duration(40*pedido) * time.Millisecond) // simula trabajo de distinta duración
	listos <- fmt.Sprintf("pedido %d listo", pedido)
}

func main() {
	// 1. Canal sin búfer: el envío espera a que alguien reciba.
	listos := make(chan string)
	for p := 3; p >= 1; p-- {
		go preparar(p, listos) // go lanza la función en una goroutine nueva
	}
	for i := 0; i < 3; i++ {
		fmt.Println(<-listos) // llegan en el orden en que terminan, no en el que se lanzaron
	}

	// 2. Canal con búfer: el envío solo espera si el búfer está lleno.
	cola := make(chan int, 2)
	cola <- 10
	cola <- 20
	fmt.Println("en el búfer:", len(cola), "de", cap(cola))
	close(cola) // ya no se envía más; lo que quedó se puede recibir
	for v := range cola {
		fmt.Println("recibido", v)
	}
	v, ok := <-cola
	fmt.Println("canal cerrado y vacío:", v, ok)

	// 3. WaitGroup: esperar a que terminen varias goroutines.
	var wg sync.WaitGroup
	for ronda := 1; ronda <= 2; ronda++ { // la misma WaitGroup se reutiliza
		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
			}()
		}
		wg.Wait()
		fmt.Println("ronda", ronda, "terminada")
	}
}
