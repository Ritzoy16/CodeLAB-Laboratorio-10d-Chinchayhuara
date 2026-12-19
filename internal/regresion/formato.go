package regresion

import (
	"math"
	"strconv"
)

// FormatearNumero presenta un número con hasta 4 decimales, sin ceros
// finales innecesarios y sin "-0". Así se muestran valores como 2.5, 26,
// 0.9308 o 7.1 sin el ruido del punto flotante.
func FormatearNumero(valor float64) string {
	redondeado := math.Round(valor*1e4) / 1e4
	if redondeado == 0 {
		redondeado = 0 // normaliza -0
	}
	return strconv.FormatFloat(redondeado, 'f', -1, 64)
}
