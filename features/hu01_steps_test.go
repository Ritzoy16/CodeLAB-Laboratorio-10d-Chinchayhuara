package features

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// registrarHU01 registra los pasos de la Historia de Usuario 01:
// carga de datos desde CSV o CLI con sus validaciones.
func registrarHU01(ctx *godog.ScenarioContext) {
	var (
		rutaCSV         string
		limpiar         func()
		filasCSV        []regresion.Observacion
		datosCLI        regresion.ConjuntoDatos
		salida          string
		codigo          int
		filaEsperada    int
		columnaEsperada string
		valorEsperado   string
	)

	limpiarArchivos := func() {
		if limpiar != nil {
			limpiar()
			limpiar = nil
		}
	}
	ctx.After(func(c context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		limpiarArchivos()
		return c, err
	})

	escribirCSV := func(nombre string, observaciones []regresion.Observacion) {
		var contenido strings.Builder
		contenido.WriteString("horas,nota\n")
		for _, o := range observaciones {
			fmt.Fprintf(&contenido, "%s,%s\n", regresion.FormatearNumero(o.X), regresion.FormatearNumero(o.Y))
		}
		rutaCSV, limpiar = crearArchivoCSVTemporal(nombre, contenido.String())
		filasCSV = observaciones
		datosCLI = regresion.ConjuntoDatos{}
	}

	ctx.Step(`^un archivo "([^"]+)" con (\d+) filas y columnas "([^"]+)"$`, func(nombre string, filas int, columnas string) error {
		limpiarArchivos()
		if columnas != "horas,nota" {
			return fmt.Errorf("el paso solo genera archivos con columnas \"horas,nota\", se pidió %q", columnas)
		}
		base := datosCanonicos().Observaciones
		if filas < 1 || filas > len(base) {
			return fmt.Errorf("el paso solo puede generar entre 1 y %d filas, se pidieron %d", len(base), filas)
		}
		escribirCSV(nombre, base[:filas])
		return nil
	})

	ctx.Step(`^el usuario ejecuta "regresion --input ([^"]+)"$`, func(archivo string) error {
		ruta := archivo
		if rutaCSV != "" && filepath.Base(rutaCSV) == archivo {
			ruta = rutaCSV
		}
		salida, codigo = ejecutarCLI("--input", ruta)
		return nil
	})

	ctx.Step(`^el sistema carga n = (\d+) observaciones$`, func(n int) error {
		esperado := fmt.Sprintf("n = %d observaciones", n)
		if !strings.Contains(salida, esperado) {
			return fmt.Errorf("se esperaba %q en la salida:\n%s", esperado, salida)
		}
		return nil
	})

	ctx.Step(`^muestra la tabla de datos cargados$`, func() error {
		if !contieneFila(salida, "horas", "nota") {
			return fmt.Errorf("la salida no muestra la cabecera de la tabla \"horas\" y \"nota\":\n%s", salida)
		}
		for i, o := range filasCSV {
			fila := []string{strconv.Itoa(i + 1), regresion.FormatearNumero(o.X), regresion.FormatearNumero(o.Y)}
			if !contieneFila(salida, fila...) {
				return fmt.Errorf("la tabla no contiene la fila %v:\n%s", fila, salida)
			}
		}
		return nil
	})

	ctx.Step(`^un archivo CSV con solo (\d+) observaci[oó]n(?:es)?$`, func(cantidad int) error {
		limpiarArchivos()
		base := datosCanonicos().Observaciones
		if cantidad < 1 || cantidad > len(base) {
			return fmt.Errorf("el paso solo puede generar entre 1 y %d observaciones, se pidieron %d", len(base), cantidad)
		}
		escribirCSV("datos.csv", base[:cantidad])
		return nil
	})

	ctx.Step(`^el usuario ejecuta la aplicación$`, func() error {
		switch {
		case rutaCSV != "":
			salida, codigo = ejecutarCLI("--input", rutaCSV)
		case datosCLI.N() > 0:
			salida, codigo = ejecutarCLI("--x", listaCLI(datosCLI.Xs()), "--y", listaCLI(datosCLI.Ys()))
		default:
			return fmt.Errorf("no hay datos preparados para ejecutar la aplicación")
		}
		return nil
	})

	ctx.Step(`^el sistema (?:muestra|informa) "([^"]+)"$`, func(texto string) error {
		if !strings.Contains(salida, texto) {
			return fmt.Errorf("se esperaba el mensaje %q en la salida:\n%s", texto, salida)
		}
		return nil
	})

	ctx.Step(`^termina con código de salida distinto de (\d+)$`, func(valor int) error {
		if codigo == valor {
			return fmt.Errorf("el código de salida fue %d y se esperaba uno distinto de %d\nSalida:\n%s", codigo, valor, salida)
		}
		return nil
	})

	ctx.Step(`^un archivo CSV con el valor "([^"]+)" en la columna "([^"]+)"$`, func(valor, columna string) error {
		limpiarArchivos()
		valorEsperado = valor
		columnaEsperada = columna
		if columna != "horas" {
			return fmt.Errorf("el paso solo soporta la columna \"horas\", se pidió %q", columna)
		}
		// Fila 1: cabecera; fila 2: observación válida; fila 3: valor inválido.
		filaEsperada = 3
		contenido := fmt.Sprintf("horas,nota\n1,3\n%s,5\n3,6\n", valor)
		rutaCSV, limpiar = crearArchivoCSVTemporal("invalido.csv", contenido)
		filasCSV = nil
		datosCLI = regresion.ConjuntoDatos{}
		return nil
	})

	ctx.Step(`^el sistema reporta la fila y columna inválida$`, func() error {
		partes := []string{
			fmt.Sprintf("fila %d", filaEsperada),
			fmt.Sprintf("columna %q", columnaEsperada),
			fmt.Sprintf("%q", valorEsperado),
		}
		for _, parte := range partes {
			if !strings.Contains(salida, parte) {
				return fmt.Errorf("se esperaba %q en la salida:\n%s", parte, salida)
			}
		}
		return nil
	})

	ctx.Step(`^no realiza ningún cálculo$`, func() error {
		for _, prohibido := range []string{"Recta de ajuste", "β₁", "β₀", "R²", "X̄", "Ȳ"} {
			if strings.Contains(salida, prohibido) {
				return fmt.Errorf("la salida contiene %q, pero no debía realizarse ningún cálculo:\n%s", prohibido, salida)
			}
		}
		return nil
	})

	ctx.Step(`^un conjunto de datos donde todos los valores de X son iguales$`, func() error {
		limpiarArchivos()
		datos, err := regresion.NuevoConjunto([]float64{5, 5, 5, 5}, []float64{2, 4, 6, 8})
		if err != nil {
			return err
		}
		datosCLI = datos
		rutaCSV = ""
		filasCSV = nil
		return nil
	})
}
