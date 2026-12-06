// Paquete partida: arma el grupo con que empieza cada partida.
//
// Semana 7: hasta la semana 6 esto vivía en main.go (crearGrupo). Se movió a
// su propio paquete porque ahora lo usan tres programas distintos: el juego de
// consola, el servidor web y el simulador.
package partida

import (
	"rpg/elemento"
	"rpg/equipo"
	"rpg/grupo"
	"rpg/objeto"
	"rpg/personaje"
)

// MonedasIniciales con que empieza el grupo. Semana 1: constante.
const MonedasIniciales = 100

// NuevoGrupo arma el party inicial: un personaje de cada clase y dos pociones.
// Semana 2: función que devuelve (valor, error) y propaga errores.
func NuevoGrupo(monedas int) (*grupo.Grupo, error) {
	espada, err := equipo.NewArma("Espada corta", equipo.Espada, 4, 0, elemento.Fisico, 30)
	if err != nil {
		return nil, err
	}
	baculo, err := equipo.NewArma("Báculo de roble", equipo.Baculo, 1, 3, elemento.Fisico, 30)
	if err != nil {
		return nil, err
	}
	vara, err := equipo.NewArma("Vara de aprendiz", equipo.Vara, 1, 3, elemento.Fisico, 30)
	if err != nil {
		return nil, err
	}

	// Semana 6: un solo constructor para las tres clases. El segundo argumento
	// es de tipo interfaz (personaje.Clase) y recibe tres tipos distintos.
	guerrero, err := personaje.New("Aldric", personaje.Guerrero{}, espada)
	if err != nil {
		return nil, err
	}
	blanco, err := personaje.New("Lumen", personaje.MagoBlanco{}, baculo)
	if err != nil {
		return nil, err
	}
	negro, err := personaje.New("Morgana", personaje.MagoNegro{}, vara)
	if err != nil {
		return nil, err
	}
	// Semana 2: llamada a una función variádica con tres argumentos.
	g, err := grupo.New(monedas, guerrero, blanco, negro)
	if err != nil {
		return nil, err
	}
	// El grupo empieza con dos pociones.
	pocion, err := objeto.NewPocion("Poción", 40, 0, 15)
	if err != nil {
		return nil, err
	}
	g.AgregarObjeto(pocion)
	g.AgregarObjeto(pocion)
	return g, nil
}
