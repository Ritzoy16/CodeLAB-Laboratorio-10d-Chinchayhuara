// Package entrada se encarga de leer y validar los datos que llegan a la
// aplicación: archivos CSV y listas pasadas por línea de comandos.
package entrada

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// ColumnasEsperadas es la cabecera obligatoria de los archivos CSV.
var ColumnasEsperadas = []string{"horas", "nota"}

// ErrorCelda indica que una celda del CSV no es numérica.
type ErrorCelda struct {
	Fila    int    // línea física del archivo (1 = cabecera)
	Columna string // nombre de la columna: "horas" o "nota"
	Valor   string
}

func (e *ErrorCelda) Error() string {
	return fmt.Sprintf("valor no numérico %q en la fila %d, columna %q", e.Valor, e.Fila, e.Columna)
}

// ErrorCabecera indica que la cabecera del CSV no tiene las columnas esperadas.
type ErrorCabecera struct {
	Encontrada []string
}

func (e *ErrorCabecera) Error() string {
	return fmt.Sprintf("cabecera inválida: se esperaban las columnas %q y se encontró %q",
		strings.Join(ColumnasEsperadas, ","), strings.Join(e.Encontrada, ","))
}

// LeerArchivoCSV abre y lee el archivo CSV indicado.
func LeerArchivoCSV(ruta string) (regresion.ConjuntoDatos, error) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return regresion.ConjuntoDatos{}, fmt.Errorf("no se pudo abrir el archivo %q: %w", ruta, err)
	}
	defer archivo.Close()

	datos, err := LeerCSV(archivo)
	if err != nil {
		return regresion.ConjuntoDatos{}, fmt.Errorf("%s: %w", ruta, err)
	}
	return datos, nil
}

// LeerCSV lee un CSV con cabecera "horas,nota" y una observación por fila.
// Las filas vacías se ignoran. Los errores de formato reportan la fila
// física del archivo y, cuando corresponde, la columna inválida.
func LeerCSV(r io.Reader) (regresion.ConjuntoDatos, error) {
	lector := csv.NewReader(r)
	lector.FieldsPerRecord = -1 // validamos la cantidad de columnas manualmente
	lector.TrimLeadingSpace = true

	var datos regresion.ConjuntoDatos
	cabeceraLeida := false

	for {
		registro, err := lector.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return regresion.ConjuntoDatos{}, fmt.Errorf("no se pudo leer el CSV: %w", err)
		}
		linea, _ := lector.FieldPos(0)

		if !cabeceraLeida {
			cabecera := normalizarCabecera(registro)
			if !cabeceraValida(cabecera) {
				return regresion.ConjuntoDatos{}, &ErrorCabecera{Encontrada: cabecera}
			}
			cabeceraLeida = true
			continue
		}

		if len(registro) != len(ColumnasEsperadas) {
			return regresion.ConjuntoDatos{}, fmt.Errorf("fila %d: se esperaban %d columnas (%s) y se encontraron %d",
				linea, len(ColumnasEsperadas), strings.Join(ColumnasEsperadas, ","), len(registro))
		}

		x, err := parsearCelda(registro[0], linea, ColumnasEsperadas[0])
		if err != nil {
			return regresion.ConjuntoDatos{}, err
		}
		y, err := parsearCelda(registro[1], linea, ColumnasEsperadas[1])
		if err != nil {
			return regresion.ConjuntoDatos{}, err
		}
		datos.Observaciones = append(datos.Observaciones, regresion.Observacion{X: x, Y: y})
	}

	return datos, nil
}

func parsearCelda(valor string, fila int, columna string) (float64, error) {
	limpio := strings.TrimSpace(valor)
	numero, err := strconv.ParseFloat(limpio, 64)
	if err != nil {
		return 0, &ErrorCelda{Fila: fila, Columna: columna, Valor: limpio}
	}
	return numero, nil
}

func normalizarCabecera(registro []string) []string {
	cabecera := make([]string, len(registro))
	for i, campo := range registro {
		limpio := strings.TrimSpace(campo)
		limpio = strings.TrimPrefix(limpio, "\ufeff")
		cabecera[i] = strings.ToLower(strings.TrimSpace(limpio))
	}
	return cabecera
}

func cabeceraValida(cabecera []string) bool {
	if len(cabecera) != len(ColumnasEsperadas) {
		return false
	}
	for i, columna := range ColumnasEsperadas {
		if cabecera[i] != columna {
			return false
		}
	}
	return true
}
