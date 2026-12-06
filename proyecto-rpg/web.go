package main

import (
	"fmt"
	"net/http"
	"time"

	"rpg/partida"
	"rpg/servidor"
	"rpg/simulacion"
)

// servirWeb inicia el RPG como servicio web.
// Semana 7: http.ListenAndServe abre el puerto y atiende cada solicitud en su
// propia goroutine. Se queda corriendo hasta que se cierre el programa (Ctrl+C).
func servirWeb(direccion string, semilla uint64) error {
	j, err := servidor.New(partida.MonedasIniciales, semilla)
	if err != nil {
		return err
	}
	fmt.Println("RPG como servicio web en http://localhost" + direccion)
	fmt.Println("Prueba:  curl http://localhost" + direccion + "/grupo")
	return http.ListenAndServe(direccion, j.Rutas())
}

// simularCombates juega n combates automáticos y muestra el resultado.
func simularCombates(clave, estrategia string, n, trabajadores int, semilla uint64) error {
	t, err := simulacion.BuscarEnemigo(clave)
	if err != nil {
		return err
	}
	inicio := time.Now()
	r, err := simulacion.Simular(t, estrategia, n, trabajadores, semilla)
	if err != nil {
		return err
	}
	fmt.Printf("3 × %s, estrategia «%s»: %d de %d combates ganados (%.1f %%).\n",
		r.Enemigo, r.Estrategia, r.Victorias, r.Combates, r.Porcentaje)
	fmt.Printf("%.1f rondas en promedio.", r.RondasPromedio)
	if r.Victorias > 0 {
		fmt.Printf(" Al ganar, al grupo le queda el %.1f %% de su vida.", r.VidaRestante)
	}
	fmt.Println()
	fmt.Printf("Goroutines trabajadoras: %d. Tiempo: %v.\n", r.Trabajadores, time.Since(inicio).Round(time.Millisecond))
	return nil
}
