// c14 · Concurrencia frente a paralelismo, medido.
// Ejecuta:  go run ./c14-concurrencia-vs-paralelismo
// Cuatro tareas de CÁLCULO y cuatro de ESPERA (como esperar la red), con 1 núcleo
// y con todos. Observa:
//   - Esperas: con 1 núcleo ya tardan ~0,5 s y no 2 s. Mientras una espera,
//     avanza otra: eso es concurrencia, y no necesita varios núcleos.
//   - Cálculo: con 1 núcleo tardan lo mismo que en secuencia; con varios núcleos
//     bajan. Eso es paralelismo, y sí necesita núcleos.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func calcular() { // trabajo de CPU puro
	x := 0
	for i := 0; i < 1_000_000_000; i++ {
		x += i % 7
	}
	_ = x
}

func esperar() { time.Sleep(500 * time.Millisecond) } // como esperar una respuesta

func medir(nucleos int, tarea func()) time.Duration {
	runtime.GOMAXPROCS(nucleos)
	inicio := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); tarea() }()
	}
	wg.Wait()
	return time.Since(inicio).Round(10 * time.Millisecond)
}

func main() {
	n := runtime.NumCPU()
	fmt.Println("núcleos de este equipo:", n)
	fmt.Println("4 esperas de 0,5 s · 1 núcleo:", medir(1, esperar), "·", n, "núcleos:", medir(n, esperar))
	fmt.Println("4 cálculos         · 1 núcleo:", medir(1, calcular), "·", n, "núcleos:", medir(n, calcular))
}
