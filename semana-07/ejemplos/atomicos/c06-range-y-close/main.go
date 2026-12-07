// c06 · close y for range: recibir hasta que el canal esté cerrado y vacío.
// Ejecuta:  go run ./c06-range-y-close
// Observa: range recibe los tres y termina solo. Cerrar no borra lo que había.
// Después, recibir de un canal cerrado y vacío no bloquea: da el valor cero y ok == false.
package main

import "fmt"

func main() {
	ch := make(chan string, 3)
	go func() {
		for _, objeto := range []string{"espada", "escudo", "poción"} {
			ch <- objeto
		}
		close(ch) // quien envía es quien cierra
	}()
	for o := range ch {
		fmt.Println("recibí", o)
	}
	v, ok := <-ch
	fmt.Printf("después: v=%q ok=%v\n", v, ok)
}
