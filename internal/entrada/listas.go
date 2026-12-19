package entrada

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// ParsearLista convierte una lista de números separados por comas ("1, 2, 3")
// en []float64. El parámetro nombre se usa en los mensajes de error (por
// ejemplo "--x").
func ParsearLista(texto, nombre string) ([]float64, error) {
	partes := strings.Split(texto, ",")
	valores := make([]float64, 0, len(partes))
	for i, parte := range partes {
		limpio := strings.TrimSpace(parte)
		numero, err := strconv.ParseFloat(limpio, 64)
		if err != nil {
			return nil, fmt.Errorf("valor no numérico %q en %s (posición %d)", limpio, nombre, i+1)
		}
		valores = append(valores, numero)
	}
	return valores, nil
}

// ConjuntoDesdeListas construye el conjunto de datos a partir de los textos
// recibidos en --x y --y.
func ConjuntoDesdeListas(textoX, textoY string) (regresion.ConjuntoDatos, error) {
	xs, err := ParsearLista(textoX, "--x")
	if err != nil {
		return regresion.ConjuntoDatos{}, err
	}
	ys, err := ParsearLista(textoY, "--y")
	if err != nil {
		return regresion.ConjuntoDatos{}, err
	}
	return regresion.NuevoConjunto(xs, ys)
}
