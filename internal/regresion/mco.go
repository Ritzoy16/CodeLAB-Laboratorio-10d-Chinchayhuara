package regresion

import (
	"fmt"
	"math"
)

// Recta representa la recta de mejor ajuste Ŷ = Intercepto + Pendiente·X.
type Recta struct {
	Intercepto float64 // β₀
	Pendiente  float64 // β₁
}

// Pendiente calcula β₁ = Σ(X-X̄)(Y-Ȳ) / Σ(X-X̄)². Devuelve ErrVarianzaXNula
// cuando el denominador es cero.
func Pendiente(sumaProductos, sumaCuadradosX float64) (float64, error) {
	if sumaCuadradosX == 0 {
		return 0, ErrVarianzaXNula
	}
	return sumaProductos / sumaCuadradosX, nil
}

// Intercepto calcula β₀ = Ȳ - β₁·X̄.
func Intercepto(pendiente, xbarra, ybarra float64) float64 {
	return ybarra - pendiente*xbarra
}

// CalcularRecta obtiene β₁ y β₀ a partir de la tabla de desviaciones
// (Pasos 2 y 3 del ajuste por MCO).
func CalcularRecta(dv Desviaciones) (Recta, error) {
	pendiente, err := Pendiente(dv.SumaProductos, dv.SumaCuadradosX)
	if err != nil {
		return Recta{}, err
	}
	return Recta{
		Intercepto: Intercepto(pendiente, dv.Xbarra, dv.Ybarra),
		Pendiente:  pendiente,
	}, nil
}

// InterpretarPendiente describe el significado de β₁ en el contexto del
// problema (horas de estudio y nota).
func InterpretarPendiente(pendiente float64) string {
	redondeado := math.Round(pendiente*1e4) / 1e4
	switch {
	case redondeado > 0:
		return fmt.Sprintf("por cada hora de estudio, la nota aumenta en promedio %s puntos",
			FormatearNumero(redondeado))
	case redondeado < 0:
		return fmt.Sprintf("por cada hora de estudio, la nota disminuye en promedio %s puntos",
			FormatearNumero(-redondeado))
	default:
		return "por cada hora de estudio, la nota no cambia en promedio"
	}
}

// InterpretarIntercepto describe el significado de β₀: la nota estimada
// cuando no hay horas de estudio.
func InterpretarIntercepto(intercepto float64) string {
	return fmt.Sprintf("con 0 horas de estudio, la nota estimada es %s",
		FormatearNumero(intercepto))
}
