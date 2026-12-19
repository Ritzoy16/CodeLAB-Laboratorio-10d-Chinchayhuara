// Package cli implementa la interfaz de línea de comandos del binario regresion.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/entrada"
	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

const (
	// CodigoOK indica una ejecución exitosa.
	CodigoOK = 0
	// CodigoErrorDatos indica un error de entrada o de dominio.
	CodigoErrorDatos = 1
	// CodigoErrorUso indica un uso incorrecto de la línea de comandos.
	CodigoErrorUso = 2
)

const uso = `Uso: regresion [opciones]

Calcula una regresión lineal por mínimos cuadrados ordinarios (MCO) sobre
pares (horas de estudio, nota) y muestra el ajuste paso a paso.

Opciones:
  -i, --input <archivo>   Archivo CSV con cabecera "horas,nota"
      --x <a,b,c>         Valores de X separados por comas (entrada por CLI)
      --y <a,b,c>         Valores de Y separados por comas (entrada por CLI)
  -h, --help              Muestra esta ayuda
`

// configuracion agrupa las opciones recibidas por línea de comandos.
type configuracion struct {
	input   string
	x       string
	y       string
	predict string
}

// Ejecutar interpreta los argumentos, ejecuta el comando y devuelve el código
// de salida del proceso. Toda la salida se escribe en los escritores dados,
// lo que permite probar la CLI sin lanzar un proceso externo.
func Ejecutar(args []string, salida, errores io.Writer) int {
	cfg, ayuda, err := parsearOpciones(args, errores)
	if err != nil {
		return CodigoErrorUso
	}
	if ayuda {
		fmt.Fprint(salida, uso)
		return CodigoOK
	}
	if err := validarOpciones(cfg); err != nil {
		fmt.Fprintf(errores, "error: %v\n\n", err)
		fmt.Fprint(errores, uso)
		return CodigoErrorUso
	}

	datos, err := cargarDatos(cfg)
	if err != nil {
		fmt.Fprintf(errores, "error: %v\n", err)
		return CodigoErrorDatos
	}
	if err := datos.Validar(); err != nil {
		fmt.Fprintf(errores, "error: %v\n", err)
		return CodigoErrorDatos
	}

	imprimirDatos(salida, datos)
	return CodigoOK
}

func parsearOpciones(args []string, errores io.Writer) (configuracion, bool, error) {
	fs := flag.NewFlagSet("regresion", flag.ContinueOnError)
	fs.SetOutput(errores)
	fs.Usage = func() { fmt.Fprint(errores, uso) }

	var (
		cfg   configuracion
		ayuda bool
	)
	fs.StringVar(&cfg.input, "input", "", "archivo CSV con cabecera horas,nota")
	fs.StringVar(&cfg.input, "i", "", "alias de --input")
	fs.StringVar(&cfg.x, "x", "", "valores de X separados por comas")
	fs.StringVar(&cfg.y, "y", "", "valores de Y separados por comas")
	fs.BoolVar(&ayuda, "help", false, "muestra la ayuda")
	fs.BoolVar(&ayuda, "h", false, "alias de --help")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return configuracion{}, true, nil
		}
		return configuracion{}, false, err
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(errores, "error: argumento no reconocido: %q\n\n", fs.Arg(0))
		fs.Usage()
		return configuracion{}, false, fmt.Errorf("argumento no reconocido: %q", fs.Arg(0))
	}
	return cfg, ayuda, nil
}

func validarOpciones(cfg configuracion) error {
	hayCSV := strings.TrimSpace(cfg.input) != ""
	hayListas := strings.TrimSpace(cfg.x) != "" || strings.TrimSpace(cfg.y) != ""

	switch {
	case hayCSV && hayListas:
		return errors.New("indique --input o --x/--y, no ambos")
	case !hayCSV && !hayListas:
		return errors.New("indique --input <archivo> o los valores --x y --y")
	case hayListas && (strings.TrimSpace(cfg.x) == "" || strings.TrimSpace(cfg.y) == ""):
		return errors.New("debe indicar tanto --x como --y")
	}
	return nil
}

func cargarDatos(cfg configuracion) (regresion.ConjuntoDatos, error) {
	if strings.TrimSpace(cfg.input) != "" {
		return entrada.LeerArchivoCSV(cfg.input)
	}
	return entrada.ConjuntoDesdeListas(cfg.x, cfg.y)
}

func imprimirDatos(salida io.Writer, datos regresion.ConjuntoDatos) {
	fmt.Fprintf(salida, "Datos cargados: n = %d observaciones\n\n", datos.N())

	filas := make([][]string, 0, datos.N())
	for i, o := range datos.Observaciones {
		filas = append(filas, []string{
			strconv.Itoa(i + 1),
			regresion.FormatearNumero(o.X),
			regresion.FormatearNumero(o.Y),
		})
	}
	escribirTabla(salida, []string{"#", "horas", "nota"}, filas)
}
