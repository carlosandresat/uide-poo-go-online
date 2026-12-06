package simulacion

import (
	"errors"
	"testing"

	"rpg/enemigo"
)

// Con la misma semilla, el resultado no depende de cuántas goroutines
// trabajen: cada combate i usa su propia semilla (semilla, i). Si alguna
// goroutine compartiera el generador de azar o un contador, esta prueba fallaría.
func TestMismoResultadoConUnaOVariasGoroutines(t *testing.T) {
	una, err := Simular(enemigo.Golem, "auto", 2000, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	ocho, err := Simular(enemigo.Golem, "auto", 2000, 8, 42)
	if err != nil {
		t.Fatal(err)
	}
	if una.Victorias != ocho.Victorias || una.RondasPromedio != ocho.RondasPromedio || una.VidaRestante != ocho.VidaRestante {
		t.Errorf("1 goroutine: %+v\n8 goroutines: %+v", una, ocho)
	}
}

// Contra tres gólems, solo atacar con armas físicas (×0,5) no alcanza.
func TestLasDebilidadesImportan(t *testing.T) {
	atacar, err := Simular(enemigo.Golem, "atacar", 500, 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	auto, err := Simular(enemigo.Golem, "auto", 500, 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	if auto.Victorias <= atacar.Victorias {
		t.Errorf("auto ganó %d y atacar %d; se esperaba que auto ganara más", auto.Victorias, atacar.Victorias)
	}
}

func TestParametrosInvalidos(t *testing.T) {
	if _, err := Simular(enemigo.Slime, "auto", 0, 1, 1); !errors.Is(err, ErrCantidadInvalida) {
		t.Errorf("n = 0: error %v; quiero ErrCantidadInvalida", err)
	}
	if _, err := Simular(enemigo.Slime, "magia", 10, 1, 1); !errors.Is(err, ErrEstrategiaDesconocida) {
		t.Errorf("estrategia «magia»: error %v; quiero ErrEstrategiaDesconocida", err)
	}
	if _, err := BuscarEnemigo("dragon"); !errors.Is(err, ErrEnemigoDesconocido) {
		t.Errorf("dragon: error %v; quiero ErrEnemigoDesconocido", err)
	}
}
