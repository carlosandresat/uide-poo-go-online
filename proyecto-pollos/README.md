# Pollería: turnos de pedidos de pollos asados

Proyecto de ejemplo del curso: el **mínimo funcional** de un trabajo final (Evaluación en Contacto con el Docente). Es un servicio web en Go para tomar pedidos de pollo asado con su número de turno, del 00 al 99, como en la pantalla de un local.

Úsalo como modelo de **alcance y presentación**, no lo copies: tu trabajo final sigue siendo tu propio sistema. El RPG del curso (`proyecto-rpg`) muestra lo mismo con más funcionalidades; este proyecto es la versión pequeña y limpia.

> En tu README van además tus datos (nombre, curso, fecha) y el objetivo de tu sistema.

## Qué hace

- Muestra el **menú**: pollo en 1/8, 1/4, 1/2 o entero; bebidas; y extras (papas pequeñas o medianas, ensalada, arroz).
- **Toma pedidos**: cada uno recibe el siguiente turno (00, 01… 99 y vuelve al 00). Un turno solo se reutiliza si su pedido anterior ya se entregó.
- Permite **agregar productos** mientras el pedido está pendiente, **cancelarlo**, y **avanzar su estado**: pendiente → listo → entregado.
- Muestra la **pantalla** de turnos listos para retirar y el **resumen** de ventas del día.

## Cómo ejecutarlo

```
go run .            # http://localhost:8080/menu
go test ./...       # todas las pruebas
go test -v ./api    # pruebas de servicios, aceptación y concurrencia, una por una
```

Desde otra terminal (en Windows, Git Bash o `curl.exe`):

```
curl localhost:8080/menu
curl -X POST localhost:8080/pedidos -d '{"cliente": "Ana", "productos": [{"codigo": "medio", "cantidad": 1}, {"codigo": "cola", "cantidad": 2}]}'
curl -X POST localhost:8080/pedidos/00/productos -d '[{"codigo": "papas-m", "cantidad": 1}]'
curl -X PUT localhost:8080/pedidos/00/estado -d '{"estado": "listo"}'
curl localhost:8080/pantalla
curl -X PUT localhost:8080/pedidos/00/estado -d '{"estado": "entregado"}'
curl localhost:8080/resumen
```

## Servicios (9)

| Método y ruta | Qué hace | Entrada JSON | Éxito | Errores |
|---|---|---|---|---|
| `GET /menu` | Productos con precio | — | 200 | — |
| `POST /pedidos` | Crea un pedido con el siguiente turno | `{"cliente", "productos": [{"codigo", "cantidad"}]}` | 201 | 400 datos inválidos · 404 producto inexistente · 409 sin turnos libres |
| `GET /pedidos` | Lista los pedidos; `?estado=listo` filtra | — | 200 | — |
| `GET /pedidos/{turno}` | Un pedido | — | 200 | 400 · 404 |
| `POST /pedidos/{turno}/productos` | Agrega productos a un pendiente | `[{"codigo", "cantidad"}]` | 200 | 400 · 404 · 409 ya no es pendiente |
| `PUT /pedidos/{turno}/estado` | Avanza el estado | `{"estado": "listo"}` | 200 | 400 · 404 · 409 transición no permitida |
| `DELETE /pedidos/{turno}` | Cancela un pendiente | — | 204 | 404 · 409 |
| `GET /pantalla` | Turnos listos y en preparación | — | 200 | — |
| `GET /resumen` | Pedidos entregados, total vendido y unidades | — | 200 | — |

Respuesta de `POST /pedidos` (verificada):

```json
{"turno":"00","cliente":"Ana","estado":"pendiente","productos":[{"codigo":"medio","nombre":"1/2 pollo","cantidad":1,"subtotal":8.5},{"codigo":"cola","nombre":"Cola 500 ml","cantidad":2,"subtotal":2}],"total":10.5}
```

## Diseño

```
proyecto-pollos/
├── main.go          arranca el servidor (ListenAndServe)
├── menu/            interfaz Producto y sus tres tipos: Pollo, Bebida, Extra
├── pedido/          Pedido: turno, productos, estado y sus reglas
├── local/           Local: los pedidos del día, el contador de turnos y el Mutex
└── api/             los 9 servicios, los structs JSON y las pruebas
```

### Diagrama de clases

```mermaid
classDiagram
    direction LR
    class Producto["menu.Producto"] {
        <<interface>>
        +Codigo() string
        +Nombre() string
        +Precio() int
        +Categoria() Categoria
    }
    class Pollo["menu.Pollo"] {
        -codigo string
        -fraccion Fraccion
        -precio int
    }
    class Bebida["menu.Bebida"] {
        -codigo string
        -nombre string
        -mililitros int
        -precio int
    }
    class Extra["menu.Extra"] {
        -codigo string
        -nombre string
        -precio int
    }
    class Menu["menu.Menu"] {
        -productos map[string]Producto
        +Buscar(codigo string) Producto, error
        +Productos() []Producto
    }
    class Pedido["pedido.Pedido"] {
        -turno int
        -cliente string
        -lineas []Linea
        -estado Estado
        +Turno() string
        +Agregar(p Producto, cantidad int) error
        +Total() int
        +Avanzar(nuevo Estado) error
    }
    class Linea["pedido.Linea"] {
        +Producto Producto
        +Cantidad int
        +Subtotal() int
    }
    class Estado["pedido.Estado"] {
        <<enumeration>>
        Pendiente
        Listo
        Entregado
    }
    class Local["local.Local"] {
        -mu sync.Mutex
        -pedidos map[int]*Pedido
        -siguiente int
        +Crear(cliente string, items []Item) Vista, error
        +Ver(turno int) Vista, error
        +Listar(estado string) []Vista
        +AgregarItems(turno int, items []Item) Vista, error
        +CambiarEstado(turno int, e Estado) Vista, error
        +Cancelar(turno int) error
        +Resumen() Resumen
    }
    class API["api.API"] {
        +Rutas() *http.ServeMux
    }

    Pollo ..|> Producto
    Bebida ..|> Producto
    Extra ..|> Producto
    Menu o-- "0..*" Producto
    Pedido *-- "0..*" Linea
    Linea --> Producto
    Pedido ..> Estado
    Local --> Menu
    Local *-- "0..100" Pedido
    API --> Local
    API --> Menu
```

### Decisiones y por qué

- **Una interfaz, tres tipos.** `Pollo`, `Bebida` y `Extra` guardan datos distintos (la fracción, los mililitros), pero el pedido solo necesita código, nombre y precio. Con la interfaz `Producto`, el total se calcula igual para todos (polimorfismo) y agregar un producto nuevo no toca `Pedido`.
- **Precios en centavos (`int`).** Con `float64`, 0,1 + 0,2 no da exactamente 0,3; con enteros, los totales son exactos. Solo el JSON los muestra en dólares.
- **Encapsulación.** Los campos de `Pedido` son privados: el estado solo cambia con `Avanzar`, que no deja saltarse pasos ni volver atrás, y los productos solo con `Agregar`, que valida la cantidad y que el pedido siga pendiente.
- **Concurrencia en `Local`, no en los handlers.** `net/http` atiende cada solicitud en su propia goroutine. `Local` tiene un `sync.Mutex` y **todos** sus métodos lo toman, también los que solo leen: así es seguro lo use quien lo use. Además devuelve copias (`Vista`), nunca el `*Pedido` interno, para que nadie lo lea sin el candado. El menú no necesita Mutex porque nunca cambia después de crearse.
- **Errores con nombre → códigos HTTP.** Cada paquete define sus errores (`ErrPedidoInexistente`, `ErrTransicion`…) y `api.responderError` los traduce con `errors.Is`: 404 lo que no existe, 409 lo que choca con el estado actual, 400 el resto.
- **Structs de transporte para el JSON.** Como las entidades no exportan sus campos, `json.Marshal(pedido)` daría `{}`. `PedidoJSON` y los demás, con etiquetas, definen qué viaja.
- **Turnos de 00 a 99 que no se pisan.** El contador vuelve a 0 después del 99, pero un turno solo se reutiliza si su pedido ya se entregó; si no, el pedido nuevo se rechaza con 409. Así dos clientes nunca tienen el mismo número a la vez.

## Cómo se integran las cuatro unidades

| Unidad | Dónde |
|---|---|
| 1 · Sintaxis, funciones, paquetes | Cuatro paquetes; constantes con `iota` (`Fraccion`, `Categoria`, `Estado`); `switch` en `responderError` |
| 2 · Colecciones, structs y métodos | `map` del menú y de los pedidos; slice de líneas; constructores `New` que devuelven `(valor, error)` |
| 3 · Encapsulación, errores e interfaces | Campos privados con getters; métodos que validan; errores con `%w` y `errors.Is`; interfaz `Producto` con tres implementaciones |
| 4 · Concurrencia, web y pruebas | `sync.Mutex` en `Local`; 9 servicios con `net/http` y JSON; pruebas unitarias, de servicios, de aceptación y de concurrencia |

## Pruebas y resultados

`go test ./...` pasa (Go 1.25.3, 7 de diciembre de 2026).

| Tipo | Prueba | Qué comprueba |
|---|---|---|
| Unitaria | `pedido/TestTurnoConDosDigitos` | 7 se muestra «07»; el turno 100 es inválido |
| Unitaria | `pedido/TestTotalYCantidades` | Medio pollo + 3 colas + papas pequeñas = $12,75; la cola se agrupa en una línea; cantidad 0 da error |
| Unitaria | `pedido/TestEstados` | No se marca listo sin productos, no se salta a entregado, no se agrega a un pedido listo |
| Servicios | `api/TestServicios` | 18 solicitudes con su código esperado: 200, 201, 204, 400, 404, 405 y 409 |
| Servicios | `api/TestMenuConServidor` | `httptest.NewServer` + `http.Get`: 11 productos |
| Aceptación | `api/TestAceptacionPedidoCompleto` | Ana pide ($10,50), agrega papas ($12,50), el pedido sale en la pantalla, lo retira y el resumen suma $12,50 |
| Aceptación | `api/TestAceptacionTurnoVuelveACero` | Con los 100 turnos ocupados, el pedido 101 da 409; entregado el 00, el siguiente recibe el 00 |
| Concurrencia | `api/TestCienPedidosSimultaneos` | 100 pedidos en 100 goroutines: 100 turnos distintos, del 00 al 99, sin repetir |

### Errores encontrados y cómo se corrigieron

- **Sin el Mutex en `Local.Crear`**, `TestCienPedidosSimultaneos` falló en las 6 ejecuciones que probamos, con `fatal error: concurrent map writes` (o `concurrent map read and map write`): Go detiene el programa cuando dos goroutines escriben el mismo `map` a la vez. Con el Mutex pasa siempre.
- **La pantalla leía dos veces** (`Listar("listo")` y `Listar("pendiente")`, dos candados distintos): entre una lectura y otra, un pedido podía cambiar de estado y salir en las dos listas o en ninguna. Se cambió a una sola lectura.

### Limitaciones

- Los pedidos viven en memoria: se pierden al cerrar el servidor.
- Un solo Mutex para todo el local: suficiente para una pollería, pero con mucho tráfico convendría separar la lectura (`sync.RWMutex`).
- No hay usuarios ni autenticación: cualquiera puede marcar un pedido como entregado.
- `go test -race` no se ejecutó porque en Windows necesita un compilador de C; la prueba de concurrencia y el error de Go con el map lo cubren.

## Para el video

1. **Presentación** (2–3 min): el problema (turnos en una pollería), las funcionalidades, las decisiones de arriba y una conclusión con pros y contras.
2. **Demostración**: los 9 servicios con `curl`, incluidos dos errores (un producto inexistente, 404; saltar a entregado, 409).
3. **Concurrencia**: `go test -v -run Simultaneos ./api`; luego comentar el Mutex de `Crear`, ejecutar otra vez y mostrar el error de Go.
