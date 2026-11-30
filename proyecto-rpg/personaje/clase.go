package personaje

import (
	"rpg/elemento"
	"rpg/equipo"
)

// Clase describe lo que distingue a una clase de personaje.
//
// Semana 6: una interfaz es un conjunto de firmas de métodos, sin campos.
// Hasta la semana 5 la clase era una constante (iota) y el código decidía con
// switch y con maps. Ahora cada clase es su propio tipo y responde por sí
// misma: agregar una clase nueva (un paladín, por ejemplo) es escribir un
// tipo nuevo con estos cuatro métodos, sin tocar Personaje ni el combate.
type Clase interface {
	Nombre() string
	Base() Base                // estadísticas iniciales
	TipoArma() equipo.TipoArma // qué armas puede usar
	Hechizos() []Hechizo       // qué magia sabe
}

// Base agrupa las estadísticas con que empieza cada clase.
type Base struct {
	Vida, MP, Ataque, Magia, Defensa int
}

// Las tres clases son structs vacíos: no guardan datos, solo tienen métodos.
//
// Semana 6: ninguno dice «implements Clase». Los tres la implementan de forma
// implícita porque tienen los cuatro métodos con la misma firma; el
// compilador lo comprueba al asignarlos a una variable de tipo Clase.
//
// Semana 6: los métodos usan receptor de valor, así que tanto Guerrero{} como
// &Guerrero{} cumplen la interfaz (compáralo con Combatiente en el paquete combate).

// Guerrero pega fuerte y aguanta; no usa magia.
type Guerrero struct{}

func (Guerrero) Nombre() string            { return "Guerrero" }
func (Guerrero) Base() Base                { return Base{Vida: 120, MP: 0, Ataque: 16, Magia: 2, Defensa: 8} }
func (Guerrero) TipoArma() equipo.TipoArma { return equipo.Espada }
func (Guerrero) Hechizos() []Hechizo       { return nil } // semana 3: un slice nil tiene len 0

// MagoBlanco cura al grupo y castiga a los no muertos con luz.
type MagoBlanco struct{}

func (MagoBlanco) Nombre() string            { return "Mago blanco" }
func (MagoBlanco) Base() Base                { return Base{Vida: 80, MP: 40, Ataque: 6, Magia: 14, Defensa: 4} }
func (MagoBlanco) TipoArma() equipo.TipoArma { return equipo.Baculo }
func (MagoBlanco) Hechizos() []Hechizo {
	return []Hechizo{
		{Nombre: "Cura", Elemento: elemento.Luz, Tipo: Curacion, Costo: 6, Potencia: 25},
		{Nombre: "Destello", Elemento: elemento.Luz, Tipo: Ataque, Costo: 5, Potencia: 12},
	}
}

// MagoNegro tiene el mayor poder mágico y tres elementos de ataque.
type MagoNegro struct{}

func (MagoNegro) Nombre() string            { return "Mago negro" }
func (MagoNegro) Base() Base                { return Base{Vida: 70, MP: 45, Ataque: 5, Magia: 18, Defensa: 3} }
func (MagoNegro) TipoArma() equipo.TipoArma { return equipo.Vara }
func (MagoNegro) Hechizos() []Hechizo {
	return []Hechizo{
		{Nombre: "Fuego", Elemento: elemento.Fuego, Tipo: Ataque, Costo: 5, Potencia: 12},
		{Nombre: "Hielo", Elemento: elemento.Hielo, Tipo: Ataque, Costo: 5, Potencia: 12},
		{Nombre: "Rayo", Elemento: elemento.Rayo, Tipo: Ataque, Costo: 5, Potencia: 12},
	}
}
