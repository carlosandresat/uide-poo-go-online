// c18 · Extra: select espera al primero de varios canales (por ejemplo, un límite de tiempo).
// Ejecuta:  go run ./c18-select-con-limite
// Observa: la búsqueda rápida responde; la lenta pierde contra el límite de 300 ms.
package main

import (
	"fmt"
	"time"
)

func buscar(demora time.Duration) chan string {
	r := make(chan string, 1)
	go func() {
		time.Sleep(demora)
		r <- fmt.Sprintf("listo en %v", demora)
	}()
	return r
}

func main() {
	for _, d := range []time.Duration{100 * time.Millisecond, time.Second} {
		select {
		case res := <-buscar(d):
			fmt.Println("respuesta:", res)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("se acabó el tiempo esperando", d)
		}
	}
}
