package regresion

import "fmt"

// MensajeR2NoDefinido es el mensaje que se informa cuando SCT = 0, es decir
// cuando todos los valores de Y son iguales y R² no está definido.
const MensajeR2NoDefinido = "R² no definido (SCT = 0)"

// MetricasAjuste reúne las medidas de bondad de ajuste de la recta.
type MetricasAjuste struct {
	SCE        float64 // suma de cuadrados de los errores: Σ(Y - Ŷ)²
	SCT        float64 // suma total de cuadrados: Σ(Y - Ȳ)²
	R2         float64 // coeficiente de determinación: 1 - SCE/SCT
	R2Definido bool    // false cuando SCT = 0
}

// CalcularMetricas calcula SCE, SCT y R² para una recta sobre el conjunto de
// datos (sección 4.5 del enunciado).
func CalcularMetricas(recta Recta, datos ConjuntoDatos) MetricasAjuste {
	predicciones := Evaluar(recta, datos)
	sce := SumaErroresCuadraticos(predicciones)

	ys := datos.Ys()
	ybarra := Promedio(ys)
	sct := 0.0
	for _, y := range ys {
		diferencia := y - ybarra
		sct += diferencia * diferencia
	}

	metricas := MetricasAjuste{SCE: sce, SCT: sct}
	if sct == 0 {
		return metricas
	}
	metricas.R2Definido = true
	metricas.R2 = 1 - sce/sct
	return metricas
}

// InterpretarR2 describe qué porcentaje de la variación de las notas explica
// el modelo y qué porcentaje restante se debe a otros factores.
func InterpretarR2(r2 float64) string {
	explicado := r2 * 100
	restante := (1 - r2) * 100
	return fmt.Sprintf("El modelo explica el %.1f %% de la variación de las notas; el %.1f %% restante se debe a otros factores",
		explicado, restante)
}
