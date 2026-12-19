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
  -p, --predict <v,...>   Predice Ŷ para uno o más valores de X separados por comas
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

	var valoresPredecir []float64
	if strings.TrimSpace(cfg.predict) != "" {
		valores, err := entrada.ParsearLista(cfg.predict, "--predict")
		if err != nil {
			fmt.Fprintf(errores, "error: %v\n\n", err)
			return CodigoErrorUso
		}
		valoresPredecir = valores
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

	desviaciones := regresion.CalcularDesviaciones(datos)
	imprimirPromedios(salida, desviaciones)
	imprimirDesviaciones(salida, desviaciones)

	recta, err := regresion.CalcularRecta(desviaciones)
	if err != nil {
		fmt.Fprintf(errores, "error: %v\n", err)
		return CodigoErrorDatos
	}
	imprimirParametros(salida, recta)

	predicciones := regresion.Evaluar(recta, datos)
	imprimirPredicciones(salida, predicciones)

	imprimirMetricas(salida, regresion.CalcularMetricas(recta, datos))

	if len(valoresPredecir) > 0 {
		imprimirNuevasPredicciones(salida, recta, valoresPredecir)
	}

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
	fs.StringVar(&cfg.predict, "predict", "", "valores de X a predecir, separados por comas")
	fs.StringVar(&cfg.predict, "p", "", "alias de --predict")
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

func imprimirPromedios(salida io.Writer, dv regresion.Desviaciones) {
	fmt.Fprintln(salida, "\nPaso 1: promedios")
	fmt.Fprintf(salida, "  X̄ = %s\n", regresion.FormatearNumero(dv.Xbarra))
	fmt.Fprintf(salida, "  Ȳ = %s\n", regresion.FormatearNumero(dv.Ybarra))
}

func imprimirDesviaciones(salida io.Writer, dv regresion.Desviaciones) {
	fmt.Fprintln(salida, "\nPaso 1: tabla de desviaciones")

	filas := make([][]string, 0, len(dv.Filas))
	for i, f := range dv.Filas {
		filas = append(filas, []string{
			strconv.Itoa(i + 1),
			regresion.FormatearNumero(f.X),
			regresion.FormatearNumero(f.Y),
			regresion.FormatearNumero(f.DX),
			regresion.FormatearNumero(f.DY),
			regresion.FormatearNumero(f.Producto),
			regresion.FormatearNumero(f.CuadradoX),
		})
	}
	escribirTabla(salida,
		[]string{"#", "X", "Y", "X-X̄", "Y-Ȳ", "(X-X̄)(Y-Ȳ)", "(X-X̄)²"},
		filas)

	fmt.Fprintf(salida, "  Σ(X-X̄)(Y-Ȳ) = %s\n", regresion.FormatearNumero(dv.SumaProductos))
	fmt.Fprintf(salida, "  Σ(X-X̄)² = %s\n", regresion.FormatearNumero(dv.SumaCuadradosX))
}

func imprimirParametros(salida io.Writer, recta regresion.Recta) {
	fmt.Fprintln(salida, "\nPaso 2: pendiente (β₁)")
	fmt.Fprintf(salida, "  β₁ = %s\n", regresion.FormatearNumero(recta.Pendiente))
	fmt.Fprintf(salida, "  %s\n", regresion.InterpretarPendiente(recta.Pendiente))

	fmt.Fprintln(salida, "\nPaso 3: intercepto (β₀)")
	fmt.Fprintf(salida, "  β₀ = %s\n", regresion.FormatearNumero(recta.Intercepto))
	fmt.Fprintf(salida, "  %s\n", regresion.InterpretarIntercepto(recta.Intercepto))

	fmt.Fprintln(salida, "\nRecta de ajuste:")
	fmt.Fprintf(salida, "  %s\n", formatearRecta(recta))
}

// formatearRecta escribe Ŷ = β₀ + β₁·X cuidando el signo de la pendiente.
func formatearRecta(recta regresion.Recta) string {
	intercepto := regresion.FormatearNumero(recta.Intercepto)
	if recta.Pendiente < 0 {
		return fmt.Sprintf("Ŷ = %s - %s·X", intercepto, regresion.FormatearNumero(-recta.Pendiente))
	}
	return fmt.Sprintf("Ŷ = %s + %s·X", intercepto, regresion.FormatearNumero(recta.Pendiente))
}

func imprimirPredicciones(salida io.Writer, predicciones []regresion.Prediccion) {
	fmt.Fprintln(salida, "\nPaso 4: predicciones y errores")

	filas := make([][]string, 0, len(predicciones))
	for i, p := range predicciones {
		filas = append(filas, []string{
			strconv.Itoa(i + 1),
			regresion.FormatearNumero(p.X),
			regresion.FormatearNumero(p.Y),
			regresion.FormatearNumero(p.YEstimada),
			regresion.FormatearNumero(p.Error),
			regresion.FormatearNumero(p.ErrorCuadrado),
		})
	}
	escribirTabla(salida, []string{"#", "X", "Y", "Ŷ", "Y-Ŷ", "(Y-Ŷ)²"}, filas)

	fmt.Fprintf(salida, "  Σ(Y-Ŷ) = %s\n", regresion.FormatearNumero(regresion.SumaErrores(predicciones)))
	fmt.Fprintf(salida, "  SCE = Σ(Y-Ŷ)² = %s\n", regresion.FormatearNumero(regresion.SumaErroresCuadraticos(predicciones)))
}

func imprimirMetricas(salida io.Writer, metricas regresion.MetricasAjuste) {
	fmt.Fprintln(salida, "\nCoeficiente de determinación")
	fmt.Fprintf(salida, "  SCE = %s\n", regresion.FormatearNumero(metricas.SCE))
	fmt.Fprintf(salida, "  SCT = %s\n", regresion.FormatearNumero(metricas.SCT))
	if !metricas.R2Definido {
		fmt.Fprintf(salida, "  %s\n", regresion.MensajeR2NoDefinido)
		return
	}
	fmt.Fprintf(salida, "  R² = %s\n", regresion.FormatearNumero(metricas.R2))
	fmt.Fprintf(salida, "  %s\n", regresion.InterpretarR2(metricas.R2))
}

func imprimirNuevasPredicciones(salida io.Writer, recta regresion.Recta, valores []float64) {
	fmt.Fprintln(salida, "\nPredicción para nuevos valores:")
	for _, x := range valores {
		fmt.Fprintf(salida, "  Para X = %s: Ŷ = %s\n",
			regresion.FormatearNumero(x),
			regresion.FormatearNumero(recta.Predecir(x)))
	}
}
