// Caso en vivo de la semana 6: lo que generó la IA con una interfaz. Ejecutar: go run main.go
package main

import "fmt"

// Notificador es una interfaz: un conjunto de métodos, sin datos ni código.
type Notificador interface {
	Enviar(mensaje string) string
}

type Correo struct{ direccion string }

// Correo implementa Notificador sin declararlo: basta con tener el método con la misma firma.
func (c Correo) Enviar(mensaje string) string {
	return "Correo a " + c.direccion + ": " + mensaje
}

type Push struct{ dispositivo string }

func (p Push) Enviar(mensaje string) string {
	return "Push a " + p.dispositivo + ": " + mensaje
}

// Avisar acepta cualquier valor que implemente Notificador: polimorfismo.
func Avisar(n Notificador, mensaje string) {
	fmt.Println(n.Enviar(mensaje))
}

func main() {
	canales := []Notificador{
		Correo{direccion: "ana@mail.ec"},
		Push{dispositivo: "celular-07"},
	}
	for _, c := range canales {
		Avisar(c, "tu pedido salió")
	}
}
