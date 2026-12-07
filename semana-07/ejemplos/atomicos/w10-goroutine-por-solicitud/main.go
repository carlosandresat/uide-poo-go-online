// w10 · El servidor atiende cada solicitud en su propia goroutine.
// Ejecuta:  go run ./w10-goroutine-por-solicitud
// Observa: cada solicitud tarda 1 s, pero 5 solicitudes simultáneas terminan en
// ~1 s y no en 5: se atienden a la vez. Por eso un dato compartido necesita Mutex.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

func main() {
	lenta := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second) // como una consulta lenta
		fmt.Fprint(w, "listo")
	})
	srv := httptest.NewServer(lenta)
	defer srv.Close()

	inicio := time.Now()
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(srv.URL)
			if err != nil {
				fmt.Println(err)
				return
			}
			resp.Body.Close()
			fmt.Printf("solicitud %d respondida a los %.1f s\n", i, time.Since(inicio).Seconds())
		}()
	}
	wg.Wait()
	fmt.Printf("5 solicitudes de 1 s: %.1f s en total\n", time.Since(inicio).Seconds())
}
