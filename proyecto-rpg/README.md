# RPG por turnos en Go

Proyecto de ejemplo del curso. Es un juego de rol clásico por turnos en la consola que, en la semana 7, también funciona como **servicio web con JSON** y trae un **simulador concurrente**. Usa todo lo visto en el curso: sintaxis, funciones y paquetes, arrays, slices y maps, structs y métodos, encapsulación y errores, interfaces, y concurrencia, servicios web y pruebas. Cada parte del código lleva un comentario `// Semana N` con el concepto que ilustra.

Es un ejemplo para leer y modificar. Tu proyecto del curso sigue siendo tu propio sistema de gestión.

## Cómo ejecutarlo

Desde esta carpeta:

```
go run .
```

Para repetir siempre la misma partida (útil para comparar con un compañero), fija la semilla del azar:

```
go run . -semilla 42
```

### Semana 7: servicio web, simulador y pruebas

```
go run . -web :8080                                  # el juego como servicio web
go run . -simular golem -n 10000                     # 10 000 combates contra tres gólems
go run . -simular golem -estrategia atacar           # lo mismo, pero solo con ataques normales
go run . -simular golem -n 100000 -trabajadores 1    # compara el tiempo con 1 goroutine
go test ./...                                        # todas las pruebas
go test -v ./servidor                                # las pruebas de los servicios, una por una
```

Con el servidor corriendo, desde otra terminal (en Windows, usa Git Bash o escribe `curl.exe`):

```
curl http://localhost:8080/grupo
curl -X POST http://localhost:8080/tienda/compras -d '{"producto": 8}'
curl -X POST "http://localhost:8080/combate?enemigo=golem"
curl -X POST http://localhost:8080/combate/acciones -d '{"accion": "magia", "hechizo": 3, "objetivo": 1}'
curl "http://localhost:8080/simulaciones?enemigo=espectro&n=2000&estrategia=atacar"
```

Los GET también se pueden abrir en el navegador.

| Método y ruta | Qué hace | Éxito | Errores |
|---|---|---|---|
| `GET /grupo` | El grupo: monedas, personajes, inventario y bolsa | 200 | — |
| `GET /grupo/{n}` | Un personaje (1 a 3) | 200 | 400 si `{n}` no es número · 404 |
| `PUT /grupo/{n}/arma` | Equipa un arma del inventario: `{"inventario": 1}` | 200 | 400 si no es de su clase · 404 |
| `GET /tienda` | El catálogo | 200 | — |
| `POST /tienda/compras` | Compra: `{"producto": 8}` | 201 | 400 JSON inválido · 404 · 409 sin monedas |
| `POST /tienda/ventas` | Vende un arma guardada: `{"inventario": 1}` | 200 | 404 |
| `POST /combate` | Empieza un combate; `?enemigo=golem` elige el enemigo | 201 | 400 · 409 si ya hay uno |
| `GET /combate` | Estado del combate y de quién es el turno | 200 | 404 si no hay |
| `POST /combate/acciones` | Actúa el personaje de turno: `atacar`, `magia`, `objeto`, `defender` o `auto` | 200 | 400 · 404 |
| `DELETE /combate` | El grupo huye | 204 | 404 |
| `GET /simulaciones` | `?enemigo=golem&n=1000&estrategia=atacar` | 200 | 400 |

## Cómo se juega

- **El grupo:** Aldric (guerrero), Lumen (mago blanco) y Morgana (mago negro). Empiezan con 100 monedas y dos pociones.
- **El menú principal:** iniciar combate, tienda (armas y objetos), cambiar equipamiento y ver grupo.
- **En combate**, cada personaje elige una acción por ronda:
  - **Atacar:** ataque normal con el **poder de ataque** del personaje más el de su arma. Su elemento es el del arma: físico, o fuego con la espada de fuego.
  - **Magia:** usa el **poder mágico**. El mago negro lanza Fuego, Hielo y Rayo. El mago blanco lanza Cura y Destello (luz). Cada hechizo gasta MP.
  - **Objeto:** usa una poción de la bolsa sobre un aliado. Si no tendría efecto (aliado caído o al máximo), no se gasta.
  - **Defender:** recibe la mitad del daño hasta la ronda siguiente.
  - **Examinar enemigo:** muestra sus debilidades y resistencias. No gasta el turno.
  - **Huir:** sale del combate sin recompensa.
- **Los enemigos** tienen debilidades y resistencias por elemento, y el físico también cuenta como elemento:

| Enemigo | Débil a (×2 o ×1,5) | Resiste (×0,5) o inmune (×0) |
|---|---|---|
| Slime | fuego | físico ×0,5 |
| Esqueleto | luz ×2, físico ×1,5 | hielo ×0,5 |
| Gólem | rayo | físico ×0,5, fuego ×0,5 |
| Espectro | luz | físico ×0 (inmune) |
| Lobo helado | fuego ×2, físico ×1,5 | hielo ×0 (inmune) |

- **Daño:** `(poder × variación − defensa / 2) × multiplicador`, con una variación al azar entre 0,9 y 1,1 y un mínimo de 1 (0 si el enemigo es inmune). La misma fórmula se aplica cuando los enemigos atacan al grupo; los personajes no tienen debilidades (multiplicador 1).
- **Al ganar** recibes las monedas de los enemigos; **al perder**, pierdes la mitad. En los dos casos el grupo se recupera por completo: todavía no hay posada.
- **La tienda** vende:
  - Armas: espadas (guerrero), báculos (mago blanco) y varas (mago negro). Lo que compras queda en el inventario hasta que lo equipas.
  - Objetos: Poción (+40 vida), Poción grande (+90 vida) y Éter (+20 MP). Van a la bolsa.
  - También compra tus armas guardadas a la mitad de su precio.

## Estructura

```
proyecto-rpg/
├── main.go           menú principal y creación del grupo
├── entrada.go        leer opciones del teclado, barras de vida
├── menu_combate.go   el combate visto por el jugador
├── menu_tienda.go    comprar y vender
├── menu_equipo.go    cambiar el arma de un personaje
├── elemento/         Fisico, Fuego, Hielo, Rayo, Luz
├── atributos/        vida, ataque, magia, defensa (lo incrustan personajes y enemigos)
├── equipo/           armas
├── objeto/           pociones (semana 6)
├── personaje/        el personaje, la interfaz Clase y las tres clases
├── enemigo/          tipos de enemigo y sus afinidades
├── grupo/            el party, las monedas, el inventario y la bolsa
├── tienda/           la interfaz Articulo, el catálogo, compra y venta
├── combate/          reglas del combate, interfaces Combatiente y ConAfinidad, fórmula de daño
├── partida/          (semana 7) el grupo inicial, que usan la consola, el servidor y el simulador
├── servidor/         (semana 7) los 11 servicios web, el Mutex, los structs JSON y sus pruebas
├── simulacion/       (semana 7) combates automáticos en paralelo: goroutines, canales y WaitGroup
└── web.go            (semana 7) arranca el servidor o el simulador desde main
```

Los paquetes `combate`, `tienda` y `grupo` no leen el teclado ni imprimen: devuelven valores y errores, y el paquete `main` decide qué mostrar. Esa separación es la que permitió, en la semana 7, convertir el juego en un servicio web sin reescribir las reglas: el paquete `servidor` hace con HTTP lo mismo que los menús hacen con el teclado.

## Diagrama de clases

Go no tiene clases: cada «clase» del diagrama es un **struct con sus métodos**, con su nombre completo (`paquete.Tipo`). Los recuadros `<<interface>>` son las interfaces de la semana 6 y los `<<enumeration>>`, los tipos con constantes `iota`. Los signos siguen la convención UML aplicada a Go: `-` es un campo o método no exportado (minúscula) y `+` uno exportado (mayúscula). Para no saturar el diagrama, los *getters* simples aparecen agrupados.

### Vista general

Solo los tipos y cómo se relacionan.

```mermaid
classDiagram
    direction LR
    class Combatiente["combate.Combatiente"] {
        <<interface>>
    }
    class ConAfinidad["combate.ConAfinidad"] {
        <<interface>>
    }
    class Clase["personaje.Clase"] {
        <<interface>>
    }
    class Articulo["tienda.Articulo"] {
        <<interface>>
    }
    class Stringer["fmt.Stringer"] {
        <<interface>>
    }
    class Guerrero["personaje.Guerrero"]
    class MagoBlanco["personaje.MagoBlanco"]
    class MagoNegro["personaje.MagoNegro"]
    class Base["personaje.Base"]
    class Atributos["atributos.Atributos"]
    class Personaje["personaje.Personaje"]
    class Hechizo["personaje.Hechizo"]
    class Enemigo["enemigo.Enemigo"]
    class Arma["equipo.Arma"]
    class Pocion["objeto.Pocion"]
    class Grupo["grupo.Grupo"]
    class Tienda["tienda.Tienda"]
    class Combate["combate.Combate"]
    class TipoArma["equipo.TipoArma"] {
        <<enumeration>>
    }
    class Elemento["elemento.Elemento"] {
        <<enumeration>>
    }
    class TipoEnemigo["enemigo.Tipo"] {
        <<enumeration>>
    }
    class TipoHechizo["personaje.TipoHechizo"] {
        <<enumeration>>
    }

    Combatiente <|-- ConAfinidad : incrusta
    Personaje ..|> Combatiente
    Enemigo ..|> ConAfinidad
    Guerrero ..|> Clase
    MagoBlanco ..|> Clase
    MagoNegro ..|> Clase
    Arma ..|> Articulo
    Pocion ..|> Articulo
    Elemento ..|> Stringer

    Personaje *-- Atributos : incrusta
    Enemigo *-- Atributos : incrusta
    Personaje o-- "1" Clase : clase
    Personaje *-- "1" Arma : arma equipada
    Personaje *-- "0..*" Hechizo : hechizos
    Clase ..> Base
    Grupo o-- "3" Personaje : miembros
    Grupo *-- "0..*" Arma : inventario
    Grupo *-- "0..*" Pocion : bolsa
    Tienda *-- "0..*" Articulo : catálogo
    Tienda ..> Grupo : cobra y paga
    Pocion ..> Personaje : Usar
    Combate --> "1" Grupo : grupo
    Combate *-- "1..3" Enemigo : enemigos
    Combate ..> Combatiente : golpear

    Arma ..> TipoArma
    Arma ..> Elemento
    Hechizo ..> Elemento
    Hechizo ..> TipoHechizo
    Enemigo ..> TipoEnemigo
```

### Detalle: campos y métodos

```mermaid
classDiagram
    direction LR

    class Combatiente["combate.Combatiente"] {
        <<interface>>
        +Nombre() string
        +Vida() VidaMax() Ataque() Defensa() int
        +EstaVivo() Defendiendo() bool
        +RecibirDano(dano int) int
    }

    class ConAfinidad["combate.ConAfinidad"] {
        <<interface>>
        +Multiplicador(el Elemento) float64
    }

    class Clase["personaje.Clase"] {
        <<interface>>
        +Nombre() string
        +Base() Base
        +TipoArma() TipoArma
        +Hechizos() []Hechizo
    }

    class Articulo["tienda.Articulo"] {
        <<interface>>
        +Nombre() string
        +Precio() int
        +Descripcion() string
    }

    class Stringer["fmt.Stringer"] {
        <<interface>>
        +String() string
    }

    class Guerrero["personaje.Guerrero"]
    class MagoBlanco["personaje.MagoBlanco"]
    class MagoNegro["personaje.MagoNegro"]

    class Base["personaje.Base"] {
        +Vida int
        +MP int
        +Ataque int
        +Magia int
        +Defensa int
    }

    class Atributos["atributos.Atributos"] {
        -vida int
        -vidaMax int
        -ataque int
        -magia int
        -defensa int
        -defendiendo bool
        +New(vidaMax, ataque, magia, defensa) Atributos, error
        +Vida() VidaMax() Ataque() Magia() Defensa() int
        +EstaVivo() Defendiendo() bool
        +RecibirDano(dano int) int
        +Curar(cantidad int) int
        +Defender()
        +DejarDeDefender()
        +Restaurar()
    }

    class Personaje["personaje.Personaje"] {
        -nombre string
        -clase Clase
        -mp int
        -mpMax int
        -arma Arma
        -hechizos []Hechizo
        +New(nombre string, clase Clase, arma Arma) *Personaje, error
        +Nombre() Clase() MP() MPMax() Arma()
        +Ataque() int
        +Magia() int
        +ElementoAtaque() Elemento
        +Hechizos() []Hechizo
        +SetNombre(nombre string) error
        +GastarMP(costo int) error
        +RecuperarMP(cantidad int) int
        +PuedeUsar(a Arma) bool
        +Equipar(a Arma) Arma, error
        +RecuperarTodo()
    }

    class Hechizo["personaje.Hechizo"] {
        +Nombre string
        +Elemento Elemento
        +Tipo TipoHechizo
        +Costo int
        +Potencia int
    }

    class Enemigo["enemigo.Enemigo"] {
        -nombre string
        -tipo enemigo.Tipo
        -oro int
        -afinidad map[Elemento]float64
        +New(t enemigo.Tipo) *Enemigo, error
        +Nombre() Tipo() Oro()
        +SetSufijo(sufijo string)
        +Multiplicador(el Elemento) float64
        +Debilidades() []Elemento
        +Resistencias() []Elemento
    }

    class Arma["equipo.Arma"] {
        -nombre string
        -tipo TipoArma
        -ataque int
        -magia int
        -elemento Elemento
        -precio int
        +NewArma(nombre, tipo, ataque, magia, elem, precio) Arma, error
        +Nombre() Tipo() Ataque() Magia() Elemento() Precio()
        +Vacia() bool
        +Descripcion() string
    }

    class Pocion["objeto.Pocion"] {
        -nombre string
        -vida int
        -mp int
        -precio int
        +NewPocion(nombre, vida, mp, precio) Pocion, error
        +Nombre() string
        +Precio() int
        +Descripcion() string
        +Usar(objetivo *Personaje) string, error
    }

    class Grupo["grupo.Grupo"] {
        -miembros [3]*Personaje
        -monedas int
        -inventario []Arma
        -bolsa []Pocion
        +New(monedas int, miembros ...*Personaje) *Grupo, error
        +Miembros() [3]*Personaje
        +Miembro(i int) *Personaje, error
        +Vivos() []*Personaje
        +TodosCaidos() bool
        +RecuperarTodos()
        +Monedas() int
        +GanarMonedas(n int) error
        +GastarMonedas(n int) error
        +Inventario() []Arma
        +AgregarArma(a Arma)
        +SacarArma(i int) Arma, error
        +Objetos() []Pocion
        +AgregarObjeto(p Pocion)
        +SacarObjeto(i int) Pocion, error
    }

    class Tienda["tienda.Tienda"] {
        -catalogo []Articulo
        +New() *Tienda, error
        +Catalogo() []Articulo
        +Comprar(g *Grupo, i int) Articulo, error
        +Vender(g *Grupo, i int) Arma, int, error
    }

    class Combate["combate.Combate"] {
        -grupo *Grupo
        -enemigos []*Enemigo
        -rng *rand.Rand
        -ronda int
        +New(g *Grupo, rng *rand.Rand) *Combate, error
        +Enemigos() []*Enemigo
        +Ronda() int
        +IniciarRonda()
        +Terminado() terminado, victoria bool
        +Recompensa() int
        +Atacar(p *Personaje, objetivo int) string, error
        +LanzarHechizo(p *Personaje, hechizo, objetivo int) string, error
        +UsarObjeto(p *Personaje, indice, objetivo int) string, error
        +Defender(p *Personaje) string
        +TurnoEnemigos() []string
        -golpear(obj Combatiente, poder int, el Elemento) string
    }

    class TipoArma["equipo.TipoArma"] {
        <<enumeration>>
        Espada
        Baculo
        Vara
    }

    class Elemento["elemento.Elemento"] {
        <<enumeration>>
        Fisico
        Fuego
        Hielo
        Rayo
        Luz
        +String() string
    }

    class TipoEnemigo["enemigo.Tipo"] {
        <<enumeration>>
        Slime
        Esqueleto
        Golem
        Espectro
        LoboHelado
    }

    class TipoHechizo["personaje.TipoHechizo"] {
        <<enumeration>>
        Ataque
        Curacion
    }

    Combatiente <|-- ConAfinidad : incrusta
    Personaje ..|> Combatiente
    Enemigo ..|> ConAfinidad
    Guerrero ..|> Clase
    MagoBlanco ..|> Clase
    MagoNegro ..|> Clase
    Arma ..|> Articulo
    Pocion ..|> Articulo
    Elemento ..|> Stringer

    Personaje *-- Atributos : incrusta
    Enemigo *-- Atributos : incrusta
    Personaje o-- "1" Clase : clase
    Personaje *-- "1" Arma : arma equipada
    Personaje *-- "0..*" Hechizo : hechizos
    Clase ..> Base
    Grupo o-- "3" Personaje : miembros
    Grupo *-- "0..*" Arma : inventario
    Grupo *-- "0..*" Pocion : bolsa
    Tienda *-- "0..*" Articulo : catálogo
    Tienda ..> Grupo : cobra y paga
    Pocion ..> Personaje : Usar
    Combate --> "1" Grupo : grupo
    Combate *-- "1..3" Enemigo : enemigos
    Combate ..> Combatiente : golpear

    Arma ..> TipoArma
    Arma ..> Elemento
    Hechizo ..> Elemento
    Hechizo ..> TipoHechizo
    Enemigo ..> TipoEnemigo
```

Cómo leer las flechas:

| Flecha | Significa | Ejemplo en Go |
|---|---|---|
| `..\|>` punteada con triángulo, **realización** | El tipo implementa la interfaz (en Go, sin declararlo) | `Pocion` y `Arma` implementan `Articulo` |
| `<\|--` triángulo, entre interfaces | Una interfaz incrusta a otra | `ConAfinidad` incluye todo `Combatiente` |
| `*--` rombo lleno, **composición** | El objeto contiene al otro y lo crea él | `Personaje` incrusta `Atributos`; `Combate` crea sus enemigos |
| `o--` rombo vacío, **agregación** | Lo agrupa, pero el otro existe por su cuenta | `Grupo` guarda punteros a personajes creados en `main.go` |
| `-->` flecha llena, **asociación** | Lo conoce y lo usa durante su vida | `Combate` tiene un puntero al `Grupo` |
| `..>` flecha punteada, **dependencia** | Solo lo usa como tipo o parámetro | `Tienda.Comprar` recibe un `*Grupo` |

Detalles propios de Go:

- **«Incrusta» no es herencia.** `Personaje` no *es un* `Atributos`: *tiene* uno, y sus métodos se promueven. Por eso se dibuja como composición y no con la flecha de herencia de Java.
- **La realización es implícita.** En Java, `class Pocion implements Articulo` está escrito en el código. En Go no está escrito en ninguna parte: las flechas `..|>` las deduce el compilador porque los métodos coinciden.
- **Las interfaces se declaran donde se usan.** `Articulo` vive en `tienda`, y `Combatiente`, en `combate`. Ni `equipo` ni `personaje` las importan.
- **Los constructores no son métodos.** `personaje.New` o `grupo.New` son funciones del paquete; aparecen dentro de la clase porque crean ese tipo.

## Dónde está cada semana

| Semana | Concepto | Dónde verlo |
|---|---|---|
| 1 | Constantes con `iota` | `elemento.go`, `arma.go`, `hechizo.go`, `enemigo.go` |
| 1 | `for` infinito + `switch` (menú) | `main.go`, `leerOpcion` en `entrada.go` |
| 1 | `switch` sin expresión | `Efectividad` en `combate/dano.go` |
| 1 | Conversión explícita de tipos | `CalcularDano` (`float64` ↔ `int`) |
| 2 | Paquetes, exportar con mayúscula | cada carpeta; `plantilla` (privado) frente a `Enemigo` (exportado) en `enemigo.go` |
| 2 | Múltiples retornos `(valor, error)` | casi todos los constructores; `Terminado()` con retornos con nombre |
| 2 | Función variádica | `grupo.New(monedas, miembros...)` |
| 2 | *Closure* | `anotar` en `TurnoEnemigos` |
| 2 | Función pura | `CalcularDano` |
| 3 | Array frente a slice | `Grupo.miembros` (array de 3) frente a `inventario` y `enemigos` (slices) |
| 3 | Map, «coma ok», valor cero | `nombres`, `catalogo`, `repetidos` en `combate.New`, `Multiplicador` |
| 3 | `append`, `make`, quitar de un slice | `Vivos`, `SacarArma`, `nombresElementos` |
| 3 | Devolver copias del slice | `Hechizos()`, `Inventario()`, `Catalogo()` |
| 3 | Orden de un map | `Debilidades()` recorre `elemento.Todos()`, no el map |
| 4 | Structs y constructores `NewX` | todos los paquetes |
| 4 | Receptor de valor frente a puntero | getters de `Atributos` frente a `RecibirDano`, `Curar` |
| 4 | Incrustación y promoción | `Personaje` y `Enemigo` incrustan `atributos.Atributos` |
| 4 | Un método que tapa al promovido | `Personaje.Ataque()` suma el arma a `Atributos.Ataque()` |
| 5 | Campos no exportados y *getters* sin `Get` | `Atributos`, `Arma`, `Personaje`, `Grupo` |
| 5 | *Setter* que valida y devuelve `error` | `SetNombre`, `GastarMP`, `Equipar`, `GastarMonedas` |
| 5 | Cuándo sí exportar campos | `Hechizo` (dato simple sin reglas) |
| 5 | `errors.New`, `fmt.Errorf` con `%w` | variables `Err...` de cada paquete |
| 5 | Propagar y reconocer con `errors.Is` | `tienda.Comprar` → `menu_tienda.go`; MP en `menu_combate.go`; `io.EOF` en `main.go` |
| 6 | Declarar una interfaz | `Clase` (`personaje/clase.go`), `Articulo` (`tienda.go`), `Combatiente` (`combate/interfaces.go`) |
| 6 | Implementación implícita | `Guerrero`, `MagoBlanco` y `MagoNegro` cumplen `Clase`; `Arma` y `Pocion` cumplen `Articulo` sin mencionarla |
| 6 | Polimorfismo | `personaje.New` recibe cualquier `Clase`; `golpear` daña a cualquier `Combatiente`; el catálogo `[]Articulo` mezcla armas y pociones |
| 6 | Interfaz de la biblioteca estándar | `Elemento.String()` cumple `fmt.Stringer`: `%s` imprime «fuego» |
| 6 | Receptor puntero y conjunto de métodos | `combate/interfaces.go`: `*Personaje` cumple `Combatiente`, `Personaje` no; las clases (receptor de valor) sirven como valor y como puntero |
| 6 | Comprobación al compilar `var _ I = (*T)(nil)` | final de `combate/interfaces.go` |
| 6 | Incrustación de interfaces | `ConAfinidad` incluye `Combatiente` y agrega `Multiplicador` |
| 6 | Aserción de tipo con «coma ok» | `obj.(ConAfinidad)` en `golpear`; `a.(equipo.Arma)` en `menu_tienda.go` |
| 6 | Switch de tipos | `switch v := art.(type)` en `tienda.Comprar` |
| 6 | Interfaz vacía `any` | `args ...any` en `anotar` (`TurnoEnemigos`) |
| 6 | Interfaz `nil` | `personaje.New` rechaza `clase == nil` |
| 7 | Goroutines con `go func() { … }()` | trabajadores de `simulacion.Simular` |
| 7 | Canal sin búfer y con búfer, `close` y `for range` | `trabajos` y `resultados` en `Simular` |
| 7 | `sync.WaitGroup` (`Add`, `Done`, `Wait`) | `Simular`; `TestComprasSimultaneas` |
| 7 | Comunicar en lugar de compartir (sin Mutex) | una sola goroutine suma los resultados en `Simular` |
| 7 | Condición de carrera y `sync.Mutex` | `Juego.mu` en `servidor/servidor.go`; `TestComprasSimultaneas` |
| 7 | Rutas con método y comodín, `r.PathValue` | `Juego.Rutas`, `numeroDeRuta` |
| 7 | Parámetros de la URL, `r.URL.Query().Get` | `empezarCombate`, `simular` |
| 7 | Códigos de estado (200, 201, 204, 400, 404, 405, 409) | `responderError` traduce cada error con `errors.Is` |
| 7 | `http.ListenAndServe` | `servirWeb` en `web.go` |
| 7 | JSON: etiquetas, `omitempty`, `Encoder` y `Decoder` | `servidor/json.go`; `leerJSON` |
| 7 | Los campos no exportados no viajan en el JSON | `TestCamposNoExportados`; structs `PersonajeJSON`, `GrupoJSON` |
| 7 | Funciones como valores | `simulacion.Estrategia` (`Actuar` o `SoloAtacar`) |
| 7 | Prueba unitaria de tabla | `combate/dano_test.go` |
| 7 | `httptest.NewRecorder` y `httptest.NewServer` + `http.Get` | `servidor/servidor_test.go` |

### Qué cambió de la semana 5 a la 6

| Antes (semana 5) | Ahora (semana 6) |
|---|---|
| `Clase` era un `int` con `iota`; un `switch` daba el nombre y dos maps daban el arma y los hechizos | `Clase` es una interfaz; cada clase es su propio tipo y responde por sí misma |
| Tres constructores: `NewGuerrero`, `NewMagoBlanco`, `NewMagoNegro` | Uno solo: `personaje.New(nombre, clase, arma)` |
| `golpear` solo recibía enemigos; el turno enemigo repetía la cuenta | `golpear` recibe un `Combatiente` y lo usan los dos bandos |
| La tienda solo vendía `equipo.Arma` | Vende cualquier `Articulo`: armas y pociones |

### Qué cambió de la semana 6 a la 7

| Antes (semana 6) | Ahora (semana 7) |
|---|---|
| Solo se jugaba en la consola | También como servicio web (`-web`) y como simulador (`-simular`) |
| `crearGrupo` vivía en `main.go` | `partida.NuevoGrupo`, porque ahora la usan tres programas |
| `combate.New` siempre elegía enemigos al azar | `combate.NewContra` permite elegirlos (lo usan el servicio y el simulador) |
| No había pruebas | Pruebas unitarias, de servicios y de concurrencia: `go test ./...` |

**Prueba en vivo de la condición de carrera:** comenta `j.mu.Lock()` y `defer j.mu.Unlock()` en `comprar` (`servidor/servidor.go`) y ejecuta varias veces `go test -count=1 -run Simultaneas ./servidor`. Las 500 compras responden 201, pero quedan menos pociones de las pagadas y las monedas no cuadran: dos goroutines leyeron el mismo saldo o escribieron la bolsa a la vez.

## Ideas para practicar

Semana 7:

1. Agrega el servicio `GET /grupo/{n}/hechizos`. ¿Qué código respondes si el personaje no sabe magia?
2. Agrega `POST /posada`: cobra 20 monedas y recupera al grupo. ¿Qué código respondes si no alcanza? Escribe su prueba con `httptest`.
3. Simula los cinco enemigos con las dos estrategias. ¿Contra cuáles no alcanza con atacar? ¿Por qué?
4. Haz que el simulador también cuente las monedas ganadas. ¿Necesitas un Mutex? ¿Por qué no?

Semanas anteriores:

1. Agrega un enemigo nuevo al catálogo con sus debilidades. ¿Cuántos archivos tuviste que tocar?
2. Agrega un hechizo **Hielo+** al mago negro: más potencia y más costo.
3. Agrega una cuarta clase, **Paladín** (espada y Cura). ¿Qué archivos tuviste que tocar? Compáralo con lo que habría costado en la versión de la semana 5.
4. Agrega un artículo nuevo a la tienda (por ejemplo, un **Amuleto** con más defensa) que cumpla `Articulo`. ¿Qué pasa en `Comprar` si no lo agregas al switch de tipos?
5. Haz que `SetNombre` rechace nombres repetidos dentro del grupo. ¿En qué paquete va esa regla?
6. Cambia la recuperación después del combate: en vez de recuperarse gratis, que el grupo pague una posada de 20 monedas. ¿Qué error devuelves si no alcanza?
