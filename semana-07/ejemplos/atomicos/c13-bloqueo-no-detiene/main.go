// c13 · Si una goroutine se bloquea, solo ELLA se pausa; el resto sigue.
// Ejecuta:  go run ./c13-bloqueo-no-detiene
// Observa: la goroutine «espera» se queda bloqueada para siempre en el canal,
// pero la otra trabaja y el programa termina normal (no hay deadlock: main avanza).
package main

import (
	"fmt"
	"time"
)

func main() {
	nunca := make(chan int)
	go func() {
		fmt.Println("espera: me bloqueo esperando un valor")
		<-nunca // nadie envía: se queda aquí
		fmt.Println("esto no se imprime")
	}()
	go func() {
		for i := 1; i <= 3; i++ {
			fmt.Println("trabajadora: paso", i)
			time.Sleep(100 * time.Millisecond)
		}
	}()
	time.Sleep(500 * time.Millisecond)
	fmt.Println("main termina; la goroutine bloqueada no impidió nada")
}
