// Comando regresion calcula una regresión lineal por mínimos cuadrados
// ordinarios (MCO) sobre pares (horas de estudio, nota).
package main

import (
	"os"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/cli"
)

func main() {
	os.Exit(cli.Ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}
