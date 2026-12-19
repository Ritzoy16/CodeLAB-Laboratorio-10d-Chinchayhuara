// Package regresion contiene el dominio de la regresión lineal por mínimos
// cuadrados ordinarios (MCO) sobre pares (horas de estudio, nota).
package regresion

import (
	"errors"
	"fmt"
)

// Observacion representa un par (X, Y): horas de estudio y nota.
type Observacion struct {
	X float64
	Y float64
}

// ConjuntoDatos es la colección de observaciones sobre la que se calcula la regresión.
type ConjuntoDatos struct {
	Observaciones []Observacion
}

var (
	// ErrDatosInsuficientes indica que hay menos de dos observaciones.
	ErrDatosInsuficientes = errors.New("Se requieren al menos 2 observaciones")

	// ErrVarianzaXNula indica que todos los valores de X son iguales, por lo
	// que la pendiente de la recta no se puede calcular.
	ErrVarianzaXNula = errors.New("Σ(X-X̄)² = 0, no se puede calcular la pendiente")
)

// NuevoConjunto construye un conjunto de datos a partir de dos listas de igual
// longitud: X (horas) e Y (notas).
func NuevoConjunto(xs, ys []float64) (ConjuntoDatos, error) {
	if len(xs) != len(ys) {
		return ConjuntoDatos{}, fmt.Errorf("las listas X e Y deben tener la misma cantidad de valores (%d != %d)", len(xs), len(ys))
	}
	observaciones := make([]Observacion, len(xs))
	for i := range xs {
		observaciones[i] = Observacion{X: xs[i], Y: ys[i]}
	}
	return ConjuntoDatos{Observaciones: observaciones}, nil
}

// N devuelve la cantidad de observaciones.
func (c ConjuntoDatos) N() int {
	return len(c.Observaciones)
}

// Xs devuelve los valores de X en el orden de las observaciones.
func (c ConjuntoDatos) Xs() []float64 {
	xs := make([]float64, c.N())
	for i, o := range c.Observaciones {
		xs[i] = o.X
	}
	return xs
}

// Ys devuelve los valores de Y en el orden de las observaciones.
func (c ConjuntoDatos) Ys() []float64 {
	ys := make([]float64, c.N())
	for i, o := range c.Observaciones {
		ys[i] = o.Y
	}
	return ys
}

// Validar comprueba que el conjunto sirva para ajustar una recta por MCO:
// se necesitan al menos dos observaciones y varianza no nula en X.
func (c ConjuntoDatos) Validar() error {
	if c.N() < 2 {
		return ErrDatosInsuficientes
	}
	primero := c.Observaciones[0].X
	todosIguales := true
	for _, o := range c.Observaciones[1:] {
		if o.X != primero {
			todosIguales = false
			break
		}
	}
	if todosIguales {
		return ErrVarianzaXNula
	}
	return nil
}
