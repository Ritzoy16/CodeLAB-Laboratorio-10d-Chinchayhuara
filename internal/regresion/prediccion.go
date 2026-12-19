package regresion

// Prediccion reúne la predicción y el error de una observación.
type Prediccion struct {
	X             float64 // valor observado de X
	Y             float64 // valor observado de Y
	YEstimada     float64 // Ŷ = β₀ + β₁·X
	Error         float64 // Y - Ŷ
	ErrorCuadrado float64 // (Y - Ŷ)²
}

// Predecir evalúa la recta en x: Ŷ = Intercepto + Pendiente·x.
func (r Recta) Predecir(x float64) float64 {
	return r.Intercepto + r.Pendiente*x
}

// Evaluar calcula, para cada observación del conjunto, la predicción Ŷ, el
// error (Y - Ŷ) y el error al cuadrado (Paso 4 del ajuste por MCO).
func Evaluar(recta Recta, datos ConjuntoDatos) []Prediccion {
	predicciones := make([]Prediccion, 0, datos.N())
	for _, o := range datos.Observaciones {
		estimada := recta.Predecir(o.X)
		errObservado := o.Y - estimada
		predicciones = append(predicciones, Prediccion{
			X:             o.X,
			Y:             o.Y,
			YEstimada:     estimada,
			Error:         errObservado,
			ErrorCuadrado: errObservado * errObservado,
		})
	}
	return predicciones
}

// SumaErrores devuelve Σ(Y - Ŷ).
func SumaErrores(predicciones []Prediccion) float64 {
	suma := 0.0
	for _, p := range predicciones {
		suma += p.Error
	}
	return suma
}

// SumaErroresCuadraticos devuelve Σ(Y - Ŷ)², es decir la SCE (suma de los
// cuadrados de los errores).
func SumaErroresCuadraticos(predicciones []Prediccion) float64 {
	suma := 0.0
	for _, p := range predicciones {
		suma += p.ErrorCuadrado
	}
	return suma
}
