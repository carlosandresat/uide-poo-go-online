// RPG por turnos: proyecto de ejemplo del curso, con lo visto hasta la semana 7.
//
// Ejecutar desde esta carpeta:   go run .
// Misma partida cada vez:        go run . -semilla 42
// Como servicio web (semana 7):  go run . -web :8080
// Simular combates (semana 7):   go run . -simular golem -n 10000
//
// Cada comentario «Semana N» señala el concepto que ilustra esa parte.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"rpg/grupo"
	"rpg/partida"
	"rpg/tienda"
)

func main() {
	semilla := flag.Uint64("semilla", 0, "semilla del azar (0 = una distinta cada vez)")
	web := flag.String("web", "", "inicia el servicio web en esa dirección, por ejemplo :8080")
	simular := flag.String("simular", "", "simula combates contra tres enemigos: slime, esqueleto, golem, espectro o lobo")
	estrategia := flag.String("estrategia", "auto", "estrategia del simulador: auto o atacar")
	n := flag.Int("n", 1000, "cuántos combates simular")
	trabajadores := flag.Int("trabajadores", 0, "goroutines del simulador (0 = una por núcleo)")
	flag.Parse()
	if *semilla == 0 {
		*semilla = uint64(time.Now().UnixNano())
	}

	// Semana 7: el mismo juego, tres formas de usarlo.
	if *web != "" {
		if err := servirWeb(*web, *semilla); err != nil {
			fmt.Println("Error del servidor:", err)
			os.Exit(1)
		}
		return
	}
	if *simular != "" {
		if err := simularCombates(*simular, *estrategia, *n, *trabajadores, *semilla); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		return
	}

	rng := rand.New(rand.NewPCG(*semilla, 0))

	// Semana 5: si algo falla al crear el mundo, no tiene sentido seguir.
	g, err := partida.NuevoGrupo(partida.MonedasIniciales)
	if err != nil {
		fmt.Println("Error al crear el grupo:", err)
		os.Exit(1)
	}
	t, err := tienda.New()
	if err != nil {
		fmt.Println("Error al crear la tienda:", err)
		os.Exit(1)
	}

	titulo("RPG POR TURNOS · POO con Go")
	fmt.Println("Tu grupo está listo para la aventura.")

	// Semana 1: el menú es un for infinito con un switch.
	for {
		fmt.Printf("\n--- MENÚ PRINCIPAL (monedas: %d) ---\n", g.Monedas())
		fmt.Println("1. Iniciar combate")
		fmt.Println("2. Tienda (armas y objetos)")
		fmt.Println("3. Cambiar equipamiento")
		fmt.Println("4. Ver grupo")
		fmt.Println("0. Salir")
		opcion, err := leerOpcion("> ", 0, 4)
		if err == nil {
			switch opcion {
			case 1:
				err = menuCombate(g, rng)
			case 2:
				err = menuTienda(g, t)
			case 3:
				err = menuEquipo(g)
			case 4:
				mostrarGrupo(g)
			case 0:
				fmt.Println("¡Hasta la próxima aventura!")
				return
			}
		}
		// Semana 5: errors.Is reconoce io.EOF aunque venga envuelto.
		if errors.Is(err, io.EOF) {
			fmt.Println("Fin de la entrada. ¡Hasta la próxima aventura!")
			return
		}
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

// mostrarGrupo imprime el estado de cada personaje.
func mostrarGrupo(g *grupo.Grupo) {
	titulo("GRUPO")
	for i, p := range g.Miembros() {
		fmt.Printf("%d. %-8s %-11s Vida %3d/%-3d %s  MP %2d/%-2d\n",
			i+1, p.Nombre(), p.Clase().Nombre(), p.Vida(), p.VidaMax(),
			barra(p.Vida(), p.VidaMax(), 10), p.MP(), p.MPMax())
		fmt.Printf("   Ataque %2d · Magia %2d · Defensa %2d · Arma: %s\n",
			p.Ataque(), p.Magia(), p.Defensa(), p.Arma().Nombre())
	}
	fmt.Printf("Monedas: %d · Armas guardadas: %d · Objetos: %d\n", g.Monedas(), len(g.Inventario()), len(g.Objetos()))
}
