// Condición de carrera y tres formas de evitarla. Ejecutar: go run main.go
// (go run -race main.go la detecta, pero en Windows necesita un compilador de C instalado.)
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

const goroutines = 1000

func sinProteger() int {
	visitas := 0
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			visitas++ // leer, sumar y escribir: otra goroutine puede meterse en medio
		}()
	}
	wg.Wait()
	return visitas
}

func conMutex() int {
	visitas := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock() // solo una goroutine a la vez entre Lock y Unlock
			visitas++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return visitas
}

func conAtomic() int64 {
	var visitas atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			visitas.Add(1) // operación atómica: no se interrumpe a la mitad
		}()
	}
	wg.Wait()
	return visitas.Load()
}

func conCanal() int {
	sumas := make(chan int)
	go func() {
		for i := 0; i < goroutines; i++ {
			sumas <- 1
		}
		close(sumas)
	}()
	visitas := 0 // solo esta goroutine toca la variable
	for s := range sumas {
		visitas += s
	}
	return visitas
}

func main() {
	fmt.Println("sin proteger:", sinProteger(), "(puede salir menos de 1000, y cambia en cada ejecución)")
	fmt.Println("con Mutex:   ", conMutex())
	fmt.Println("con atomic:  ", conAtomic())
	fmt.Println("con canal:   ", conCanal())
}
