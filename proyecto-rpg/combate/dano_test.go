package combate

import "testing"

// Semana 7: prueba unitaria. go test ejecuta cada función que empieza con Test
// y recibe *testing.T. CalcularDano es pura (semana 2), así que basta con
// darle datos y comparar el resultado: no hace falta servidor ni consola.
//
// Es una prueba «de tabla»: cada fila es un caso. Agregar un caso es agregar una fila.
func TestCalcularDano(t *testing.T) {
	casos := []struct {
		nombre                   string
		poder, defensa           int
		multiplicador, variacion float64
		quiero                   int
	}{
		{"golpe normal", 20, 8, 1, 1, 16},            // 20 − 8/2 = 16
		{"débil al elemento", 20, 8, 2, 1, 32},       // 16 × 2
		{"resiste el elemento", 20, 8, 0.5, 1, 8},    // 16 × 0,5
		{"inmune", 20, 8, 0, 1, 0},                   // multiplicador 0 → 0
		{"defensa enorme, mínimo 1", 3, 50, 1, 1, 1}, // 3 − 25 < 1 → 1
		{"variación alta", 20, 8, 1, 1.1, 18},        // 22 − 4 = 18
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := CalcularDano(c.poder, c.defensa, c.multiplicador, c.variacion)
			if got != c.quiero {
				t.Errorf("CalcularDano(%d, %d, %v, %v) = %d; quiero %d",
					c.poder, c.defensa, c.multiplicador, c.variacion, got, c.quiero)
			}
		})
	}
}
