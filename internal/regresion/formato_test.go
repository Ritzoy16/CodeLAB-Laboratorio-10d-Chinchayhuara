package regresion

import "testing"

func TestFormatearNumero(t *testing.T) {
	casos := []struct {
		nombre   string
		valor    float64
		esperado string
	}{
		{"entero", 26, "26"},
		{"un decimal", 2.5, "2.5"},
		{"ruido de punto flotante", 7.1000000000000005, "7.1"},
		{"cuatro decimales", 0.9307692307692308, "0.9308"},
		{"cero negativo", -0.00001, "0"},
		{"negativo", -1.5, "-1.5"},
		{"sin ceros finales", 1.8000000000000003, "1.8"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			obtenido := FormatearNumero(caso.valor)
			if obtenido != caso.esperado {
				t.Errorf("FormatearNumero(%v) = %q, se esperaba %q", caso.valor, obtenido, caso.esperado)
			}
		})
	}
}
