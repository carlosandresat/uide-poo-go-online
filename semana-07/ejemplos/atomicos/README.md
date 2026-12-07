# Ejemplos atómicos · Semana 7

Cada carpeta es un programa mínimo que demuestra **una sola idea**. Están en orden de importancia: en la sesión se revisan los primeros de cada tema y el resto queda para practicar por tu cuenta.

Se ejecutan desde esta carpeta (`semana-07/ejemplos/atomicos`), que tiene su propio `go.mod`:

```
go run ./c01-orden-al-azar
go test -v ./w08-prueba-recorder
```

Algunos conviene ejecutarlos **varias veces**: el resultado cambia en cada ejecución, y eso es justamente lo que demuestran.

## Concurrencia

| # | Carpeta | Qué demuestra | Qué observar |
|---|---|---|---|
| 1 | `c01-orden-al-azar` | Las goroutines no tienen un orden fijo | Ejecútalo 3 veces: el orden de las líneas cambia |
| 2 | `c02-main-no-espera` | Si `main` termina, el programa termina | Casi siempre solo aparece «fin de main», a veces alguna línea más |
| 3 | `c03-waitgroup` | `Add`, `Done`, `Wait`, y reutilizar la WaitGroup | Dos rondas con la misma WaitGroup |
| 4 | `c04-canal-sin-bufer` | El envío espera a un receptor | «envié» aparece recién al segundo, cuando `main` recibe |
| 5 | `c05-canal-con-bufer` | Con búfer, el envío solo espera si está lleno; orden FIFO | `len` y `cap`; descomenta el tercer envío para ver el *deadlock* |
| 6 | `c06-range-y-close` | `close` y `for range`; `v, ok` después de cerrar | `range` recibe todo y termina; luego `ok == false` |
| 7 | `c07-deadlock` | Todas las goroutines dormidas | `fatal error: all goroutines are asleep - deadlock!` |
| 8 | `c08-panic-canal-cerrado` | Lo que sí da *panic*: enviar a un canal cerrado o cerrarlo dos veces | Recibir de uno cerrado no da *panic* |
| 9 | `c09-carrera` | Condición de carrera | Ejecútalo 3 veces: casi nunca da 100000 y cambia cada vez |
| 10 | `c10-mutex` | `sync.Mutex` | Siempre 100000 |
| 11 | `c11-atomic` | `atomic.Int64` | Siempre 100000, sin candados |
| 12 | `c12-canal-como-dueno` | Comunicar en lugar de compartir | Siempre 100000, sin Mutex: solo `main` suma |
| 13 | `c13-bloqueo-no-detiene` | Una goroutine bloqueada no detiene a las demás | El programa termina normal |
| 14 | `c14-concurrencia-vs-paralelismo` | Esperas frente a cálculo, con 1 núcleo y con todos | Las esperas ya se solapan con 1 núcleo; el cálculo solo baja con varios |
| 15 | `c15-goroutines-baratas` | 100 000 goroutines a la vez | Pila por goroutine (8 KB en Windows) y cuántos hilos las ejecutan |
| 16 | `c16-atomic-value` | `atomic.Value`: leer y reemplazar un valor completo | Cada lectora ve la configuración vieja o la nueva, nunca una mezcla |
| 17 | `c17-variable-del-bucle` | Cada vuelta del `for` tiene su variable (Go 1.22+) | Salen 0 a 4; antes de Go 1.22 salía 5 5 5 5 5 |
| 18 | `c18-select-con-limite` | Extra: `select` con límite de tiempo | La búsqueda lenta pierde contra el límite |

## Servicios web

| # | Carpeta | Qué demuestra | Qué observar |
|---|---|---|---|
| 1 | `w01-servidor-minimo` | `HandleFunc` + `ListenAndServe` | Abre http://localhost:8081/estado; Ctrl+C para cerrar |
| 2 | `w02-rutas-metodo-comodin` | Método y comodín en la ruta, `r.PathValue` | 200, 404 del handler, 405 y 404 del enrutador |
| 3 | `w03-parametros-url` | `r.URL.Query().Get` | Una clave que no viene da `""` |
| 4 | `w04-codigos-y-orden` | `WriteHeader` antes del cuerpo | Al revés, el 201 se pierde y sale 200 |
| 5 | `w05-json-etiquetas` | Etiquetas, `omitempty`, campos en minúscula | La etiqueta es opcional; `mp` nunca aparece |
| 6 | `w06-json-unmarshal` | Claves de más, mayúsculas y tipos equivocados | Solo el tipo equivocado y el JSON mal escrito dan error |
| 7 | `w07-decoder-encoder` | Leer el cuerpo y responder JSON en un handler | 201 o 400 según el JSON |
| 8 | `w08-prueba-recorder` | `httptest.NewRecorder` | `go test -v ./w08-prueba-recorder` |
| 9 | `w09-prueba-servidor` | `httptest.NewServer` + `http.Get` | `go test -v ./w09-prueba-servidor` |
| 10 | `w10-goroutine-por-solicitud` | Cada solicitud corre en su propia goroutine | 5 solicitudes de 1 s terminan en ~1 s |
| 11 | `w11-handler-sin-metodo` | Un patrón sin método atiende todos | El handler revisa `r.Method` |
| 12 | `w12-json-maps-y-slices` | `json.Marshal` con maps y slices | Las claves del map salen ordenadas |

Todos se ejecutaron con Go 1.25 antes de publicarlos. Los que dependen del planificador (`c01`, `c02`, `c09`) dan resultados distintos en cada equipo y en cada ejecución; los tiempos de `c14` dependen de los núcleos y de la carga del equipo.
