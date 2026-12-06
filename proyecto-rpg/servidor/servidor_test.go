package servidor

// Semana 7: pruebas de servicios con net/http/httptest.
//
// Dos formas de probar un servicio sin abrir el navegador:
//   - httptest.NewRecorder: llama al handler directo, en memoria, sin red.
//     El «recorder» guarda el código, los encabezados y el cuerpo que escribió.
//   - httptest.NewServer: levanta un servidor de verdad en un puerto libre de
//     localhost; se le habla con un cliente HTTP normal (http.Get, http.Post).
//
// Ejecutar desde la carpeta del proyecto:  go test ./...   (o go test -v ./servidor)

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"rpg/partida"
)

// nuevoJuego crea una partida para cada prueba (las pruebas no comparten estado).
func nuevoJuego(t *testing.T, monedas int) *Juego {
	t.Helper()
	j, err := New(monedas, 42)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// pedir hace una solicitud con NewRecorder y devuelve lo que respondió.
func pedir(j *Juego, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	j.Rutas().ServeHTTP(rec, req)
	return rec
}

func TestVerGrupo(t *testing.T) {
	j := nuevoJuego(t, partida.MonedasIniciales)
	rec := pedir(j, "GET", "/grupo", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("código %d; quiero 200", rec.Code)
	}
	var g GrupoJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil { // JSON → struct
		t.Fatalf("el cuerpo no es JSON válido: %v", err)
	}
	if g.Monedas != 100 || len(g.Miembros) != 3 || len(g.Bolsa) != 2 {
		t.Errorf("monedas %d, miembros %d, bolsa %d; quiero 100, 3 y 2", g.Monedas, len(g.Miembros), len(g.Bolsa))
	}
}

func TestComprarPocion(t *testing.T) {
	j := nuevoJuego(t, partida.MonedasIniciales)
	rec := pedir(j, "POST", "/tienda/compras", `{"producto": 8}`) // 8 = Poción, 15 monedas

	if rec.Code != http.StatusCreated {
		t.Fatalf("código %d; quiero 201. Cuerpo: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"monedas":85`) {
		t.Errorf("cuerpo %s; quiero monedas 85", rec.Body)
	}
}

// Una prueba de tabla: cada fila es una solicitud y el código que debe responder.
func TestCodigosDeEstado(t *testing.T) {
	casos := []struct {
		metodo, ruta, cuerpo string
		codigo               int
	}{
		{"GET", "/grupo/2", "", 200},                          // Lumen
		{"GET", "/grupo/7", "", 404},                          // no hay personaje 7
		{"GET", "/grupo/dos", "", 400},                        // {n} no es un número
		{"POST", "/tienda/compras", `{"producto": 99}`, 404},  // no existe ese producto
		{"POST", "/tienda/compras", `{"producto": 3}`, 409},   // Espada de luz: 200 monedas
		{"POST", "/tienda/compras", `hola`, 400},              // no es JSON
		{"POST", "/tienda/compras", `{"producto": "8"}`, 400}, // texto donde va un número
		{"DELETE", "/tienda", "", 405},                        // la ruta existe, el método no
		{"GET", "/posada", "", 404},                           // la ruta no existe
		{"GET", "/combate", "", 404},                          // todavía no hay combate
		{"POST", "/combate?enemigo=dragon", "", 400},          // enemigo desconocido
		{"POST", "/combate?enemigo=slime", "", 201},           // empieza el combate
		{"POST", "/combate", "", 409},                         // ya hay uno en curso
		{"POST", "/combate/acciones", `{"accion":"bailar"}`, 400},
		{"DELETE", "/combate", "", 204}, // huir: sin contenido
	}
	j := nuevoJuego(t, partida.MonedasIniciales) // una sola partida: las filas van en orden
	for _, c := range casos {
		rec := pedir(j, c.metodo, c.ruta, c.cuerpo)
		if rec.Code != c.codigo {
			t.Errorf("%s %s %s → %d; quiero %d. Cuerpo: %s", c.metodo, c.ruta, c.cuerpo, rec.Code, c.codigo, rec.Body)
		}
	}
}

// Un combate completo por HTTP, en modo automático, hasta que termine.
func TestCombateCompleto(t *testing.T) {
	j := nuevoJuego(t, partida.MonedasIniciales)
	if rec := pedir(j, "POST", "/combate?enemigo=esqueleto", ""); rec.Code != http.StatusCreated {
		t.Fatalf("empezar: código %d", rec.Code)
	}
	for i := 0; i < 50; i++ {
		rec := pedir(j, "POST", "/combate/acciones", `{"accion":"auto"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("acción %d: código %d, %s", i+1, rec.Code, rec.Body)
		}
		var res ResultadoAccion
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Terminado {
			if !res.Victoria || res.Monedas != 120 { // 100 + 20 del esqueleto
				t.Errorf("victoria %v, monedas %d; quiero true y 120", res.Victoria, res.Monedas)
			}
			return
		}
	}
	t.Error("el combate no terminó en 50 acciones")
}

// La segunda forma: un servidor de prueba de verdad y un cliente HTTP.
func TestTiendaConServidorDePrueba(t *testing.T) {
	j := nuevoJuego(t, partida.MonedasIniciales)
	srv := httptest.NewServer(j.Rutas()) // escucha en http://127.0.0.1:<puerto libre>
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/tienda") // el mismo cliente que usarías contra cualquier sitio
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("código %d; quiero 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type %q; quiero application/json", ct)
	}
	var catalogo []ArticuloJSON
	if err := json.NewDecoder(resp.Body).Decode(&catalogo); err != nil {
		t.Fatal(err)
	}
	if len(catalogo) != 10 || catalogo[7].Nombre != "Poción" {
		t.Errorf("catálogo de %d artículos; quiero 10, con la Poción en el 8", len(catalogo))
	}
}

// Semana 7: condición de carrera. 500 compras llegan al mismo tiempo, cada una
// en su goroutine, como pasaría en el servidor real. Con 10 000 monedas y
// pociones de 15, deben salir 500 compras, quedar 2 500 monedas y 502 pociones.
//
// Prueba esto en vivo: comenta j.mu.Lock() y defer j.mu.Unlock() en comprar
// (servidor.go) y ejecuta varias veces  go test -run Simultaneas ./servidor
// Salen menos pociones de las pagadas o monedas que no cuadran, y a veces un
// error fatal. Con -race (requiere un compilador de C) Go lo detecta siempre.
func TestComprasSimultaneas(t *testing.T) {
	const compras = 500
	j := nuevoJuego(t, 10_000)
	rutas := j.Rutas()

	var wg sync.WaitGroup
	codigos := make(chan int, compras) // con búfer: ninguna goroutine espera al enviar
	for i := 0; i < compras; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("POST", "/tienda/compras", strings.NewReader(`{"producto": 8}`))
			rec := httptest.NewRecorder()
			rutas.ServeHTTP(rec, req)
			codigos <- rec.Code
		}()
	}
	wg.Wait()      // espera a que las 500 terminen
	close(codigos) // nadie más va a enviar: el range de abajo puede terminar

	exitosas := 0
	for c := range codigos {
		if c == http.StatusCreated {
			exitosas++
		}
	}
	monedas, pociones := j.grupo.Monedas(), len(j.grupo.Objetos())
	if exitosas != compras || monedas != 2_500 || pociones != 502 {
		t.Errorf("compras exitosas %d, monedas %d, pociones %d; quiero %d, 2500 y 502",
			exitosas, monedas, pociones, compras)
	}
}

// Semana 5 + 7: los campos en minúscula no viajan en el JSON.
// Por eso el servidor arma GrupoJSON en vez de convertir el grupo directo.
func TestCamposNoExportados(t *testing.T) {
	j := nuevoJuego(t, partida.MonedasIniciales)
	datos, err := json.Marshal(j.grupo)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != "{}" {
		t.Errorf("json.Marshal(grupo) = %s; quiero {}", datos)
	}
}
