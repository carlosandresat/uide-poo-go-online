package personaje

import "rpg/elemento"

// TipoHechizo separa los hechizos que dañan de los que curan.
// Semana 1: constantes con iota.
type TipoHechizo int

const (
	Ataque TipoHechizo = iota
	Curacion
)

// Hechizo es un dato simple, sin reglas que proteger: por eso sus campos
// van en mayúscula (exportados). Compáralo con Personaje, que sí tiene
// reglas (la vida no baja de 0, el MP no se gasta si no alcanza) y por eso
// esconde sus campos.
// Semana 4: struct. Semana 5: cuándo exportar campos y cuándo no.
// Semana 6: qué hechizos sabe cada clase lo decide la propia clase (clase.go).
type Hechizo struct {
	Nombre   string
	Elemento elemento.Elemento
	Tipo     TipoHechizo
	Costo    int // MP que gasta
	Potencia int // se suma al poder mágico de quien lo lanza
}
