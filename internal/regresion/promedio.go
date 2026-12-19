package regresion

// Promedio devuelve la media aritmética de los valores (0 si la lista está vacía).
func Promedio(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	suma := 0.0
	for _, valor := range valores {
		suma += valor
	}
	return suma / float64(len(valores))
}

// FilaDesviacion contiene las desviaciones de una observación respecto a los
// promedios, junto con el producto y el cuadrado que alimentan las fórmulas
// de MCO.
type FilaDesviacion struct {
	X         float64 // valor original de X
	Y         float64 // valor original de Y
	DX        float64 // X - X̄
	DY        float64 // Y - Ȳ
	Producto  float64 // (X - X̄)(Y - Ȳ)
	CuadradoX float64 // (X - X̄)²
}

// Desviaciones reúne los promedios, la tabla de desviaciones y las sumas que
// se usan en los pasos 2 y 3 del ajuste por MCO.
type Desviaciones struct {
	Xbarra         float64 // X̄
	Ybarra         float64 // Ȳ
	Filas          []FilaDesviacion
	SumaProductos  float64 // Σ(X - X̄)(Y - Ȳ)
	SumaCuadradosX float64 // Σ(X - X̄)²
}

// CalcularDesviaciones construye la tabla de desviaciones del Paso 1:
// promedios, desviaciones respecto a la media y las sumas de productos y
// cuadrados.
func CalcularDesviaciones(datos ConjuntoDatos) Desviaciones {
	xs := datos.Xs()
	ys := datos.Ys()

	dv := Desviaciones{
		Xbarra: Promedio(xs),
		Ybarra: Promedio(ys),
		Filas:  make([]FilaDesviacion, 0, datos.N()),
	}
	for i := range xs {
		dx := xs[i] - dv.Xbarra
		dy := ys[i] - dv.Ybarra
		fila := FilaDesviacion{
			X:         xs[i],
			Y:         ys[i],
			DX:        dx,
			DY:        dy,
			Producto:  dx * dy,
			CuadradoX: dx * dx,
		}
		dv.Filas = append(dv.Filas, fila)
		dv.SumaProductos += fila.Producto
		dv.SumaCuadradosX += fila.CuadradoX
	}
	return dv
}
