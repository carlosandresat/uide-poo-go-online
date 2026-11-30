package combate

import (
	"rpg/elemento"
	"rpg/enemigo"
	"rpg/personaje"
)

// Combatiente es cualquiera que pueda pelear: un personaje o un enemigo.
//
// Semana 6: una interfaz es un conjunto de firmas de métodos. Personaje y
// Enemigo ya tenían estos métodos (casi todos promovidos desde
// atributos.Atributos, que los dos incrustan), así que la cumplen sin
// cambiar una línea: la implementación en Go es implícita.
type Combatiente interface {
	Nombre() string
	Vida() int
	VidaMax() int
	Ataque() int
	Defensa() int
	EstaVivo() bool
	Defendiendo() bool
	RecibirDano(dano int) int
}

// ConAfinidad es un Combatiente que además tiene debilidades y resistencias.
//
// Semana 6: incrustación de interfaces. ConAfinidad pide todos los métodos de
// Combatiente y, además, Multiplicador. Enemigo la cumple; Personaje no,
// porque no tiene Multiplicador.
type ConAfinidad interface {
	Combatiente
	Multiplicador(el elemento.Elemento) float64
}

// Comprobación en tiempo de compilación: si alguien borra o cambia uno de
// los métodos, el programa deja de compilar aquí, con un mensaje claro.
// El _ descarta la variable; solo importa que la asignación sea válida.
//
// Semana 6: receptores y conjuntos de métodos. Se usa *Personaje (puntero)
// porque varios métodos tienen receptor puntero: Ataque y Nombre en
// Personaje, y RecibirDano en Atributos. Esta línea no compilaría:
//
//	var _ Combatiente = personaje.Personaje{}
//
// «personaje.Personaje does not implement Combatiente (method Ataque has pointer receiver)».
var (
	_ Combatiente = (*personaje.Personaje)(nil)
	_ Combatiente = (*enemigo.Enemigo)(nil)
	_ ConAfinidad = (*enemigo.Enemigo)(nil)
)
