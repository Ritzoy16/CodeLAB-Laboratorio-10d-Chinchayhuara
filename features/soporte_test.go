package features

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/cli"
	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// inicializarEscenario registra los pasos de todas las historias de usuario.
// godog invoca esta función una vez por escenario, de modo que las variables
// declaradas en cada registrarHUxx viven solo durante ese escenario.
func inicializarEscenario(ctx *godog.ScenarioContext) {
	registrarHU01(ctx)
	registrarHU02(ctx)
	registrarHU03(ctx)
	registrarHU04(ctx)
	registrarHU05(ctx)
}

// datosCanonicos devuelve el conjunto X = [1, 2, 3, 4], Y = [3, 5, 6, 10]
// que produce los promedios 2.5 y 6.0, la recta Ŷ = 0.5 + 2.2·X y
// R² = 0.9308 mencionados en el enunciado.
func datosCanonicos() regresion.ConjuntoDatos {
	return regresion.ConjuntoDatos{Observaciones: []regresion.Observacion{
		{X: 1, Y: 3},
		{X: 2, Y: 5},
		{X: 3, Y: 6},
		{X: 4, Y: 10},
	}}
}

// ejecutarCLI ejecuta la interfaz de línea de comandos con los argumentos
// dados y devuelve la salida combinada (stdout + stderr) y el código de salida.
func ejecutarCLI(args ...string) (string, int) {
	var salida, errores bytes.Buffer
	codigo := cli.Ejecutar(args, &salida, &errores)
	return salida.String() + errores.String(), codigo
}

// crearArchivoCSVTemporal escribe un CSV en un directorio temporal y devuelve
// su ruta junto con una función para limpiar el directorio al terminar.
func crearArchivoCSVTemporal(nombre, contenido string) (string, func()) {
	dir, err := os.MkdirTemp("", "regresion-bdd-")
	if err != nil {
		panic(fmt.Sprintf("no se pudo crear el directorio temporal: %v", err))
	}
	ruta := filepath.Join(dir, nombre)
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		_ = os.RemoveAll(dir)
		panic(fmt.Sprintf("no se pudo escribir el CSV temporal: %v", err))
	}
	return ruta, func() { _ = os.RemoveAll(dir) }
}

// parsearLista convierte "[1, 2, 3, 4]" en []float64.
func parsearLista(texto string) ([]float64, error) {
	limpio := strings.TrimSpace(texto)
	limpio = strings.TrimPrefix(limpio, "[")
	limpio = strings.TrimSuffix(limpio, "]")
	if strings.TrimSpace(limpio) == "" {
		return []float64{}, nil
	}
	partes := strings.Split(limpio, ",")
	valores := make([]float64, 0, len(partes))
	for _, parte := range partes {
		numero, err := strconv.ParseFloat(strings.TrimSpace(parte), 64)
		if err != nil {
			return nil, fmt.Errorf("no se pudo interpretar el número %q de la lista %q", parte, texto)
		}
		valores = append(valores, numero)
	}
	return valores, nil
}

// formatearLista presenta una lista de números como "[a, b, c]".
func formatearLista(valores []float64) string {
	partes := make([]string, len(valores))
	for i, valor := range valores {
		partes[i] = regresion.FormatearNumero(valor)
	}
	return "[" + strings.Join(partes, ", ") + "]"
}

// listaCLI convierte números al formato que esperan --x y --y ("1,2,3").
func listaCLI(valores []float64) string {
	partes := make([]string, len(valores))
	for i, valor := range valores {
		partes[i] = regresion.FormatearNumero(valor)
	}
	return strings.Join(partes, ",")
}

// cerca compara dos números con una tolerancia absoluta.
func cerca(obtenido, esperado, tolerancia float64) error {
	if math.Abs(obtenido-esperado) > tolerancia {
		return fmt.Errorf("se obtuvo %v y se esperaba %v (tolerancia %g)", obtenido, esperado, tolerancia)
	}
	return nil
}

// compararLista compara dos listas de números con una tolerancia absoluta.
func compararLista(obtenidos, esperados []float64, tolerancia float64) error {
	if len(obtenidos) != len(esperados) {
		return fmt.Errorf("se obtuvieron %d valores %s y se esperaban %d valores %s",
			len(obtenidos), formatearLista(obtenidos), len(esperados), formatearLista(esperados))
	}
	for i := range esperados {
		if err := cerca(obtenidos[i], esperados[i], tolerancia); err != nil {
			return fmt.Errorf("valor %d: %w", i+1, err)
		}
	}
	return nil
}

// contieneFila indica si alguna línea de la salida contiene, en orden y de
// forma contigua, todas las celdas indicadas (separadas por espacios).
func contieneFila(salida string, celdas ...string) bool {
	for _, linea := range strings.Split(salida, "\n") {
		if contieneSubsecuencia(strings.Fields(linea), celdas) {
			return true
		}
	}
	return false
}

func contieneSubsecuencia(campos, buscados []string) bool {
	if len(buscados) == 0 || len(buscados) > len(campos) {
		return false
	}
	for inicio := 0; inicio+len(buscados) <= len(campos); inicio++ {
		coincide := true
		for i, buscado := range buscados {
			if campos[inicio+i] != buscado {
				coincide = false
				break
			}
		}
		if coincide {
			return true
		}
	}
	return false
}
