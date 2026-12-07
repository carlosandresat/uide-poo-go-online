// c04 · Canal sin búfer: el envío espera hasta que alguien recibe.
// Ejecuta:  go run ./c04-canal-sin-bufer
// Observa: «envié» aparece recién después de que main recibe (1 segundo después).
// Envío y recepción se sincronizan: son una entrega de mano en mano.
package main

import (
	"fmt"
	"time"
)

func main() {
	inicio := time.Now()
	ch := make(chan int) // sin búfer
	go func() {
		fmt.Println("la goroutine va a enviar 7")
		ch <- 7 // se queda aquí hasta que main reciba
		fmt.Printf("envié (a los %.1f s)\n", time.Since(inicio).Seconds())
	}()
	time.Sleep(time.Second) // main tarda en llegar a recibir
	v := <-ch
	fmt.Printf("main recibió %d (a los %.1f s)\n", v, time.Since(inicio).Seconds())
	time.Sleep(50 * time.Millisecond) // deja imprimir a la goroutine
}
