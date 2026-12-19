package features

import (
	"fmt"
	"math"
	"math/big"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// registrarHU03 registra los pasos de la Historia de Usuario 03:
// cálculo de la pendiente β₁ y del intercepto β₀ por MCO (Pasos 2 y 3).
func registrarHU03(ctx *godog.ScenarioContext) {
	var (
		sumaProductos  float64
		sumaCuadradosX float64
		beta1Dado      float64
		xbarraDada     float64
		ybarraDada     float64
		pendiente      float64
		intercepto     float64
		recta          regresion.Recta
		datos          regresion.ConjuntoDatos
		ultimoCalculo  string
	)

	ctx.Step(`^Σ\(X-X̄\)\(Y-Ȳ\) = (-?[0-9.]+) y Σ\(X-X̄\)² = (-?[0-9.]+)$`, func(productos, cuadrados float64) error {
		sumaProductos = productos
		sumaCuadradosX = cuadrados
		return nil
	})

	ctx.Step(`^el sistema calcula β₁$`, func() error {
		valor, err := regresion.Pendiente(sumaProductos, sumaCuadradosX)
		if err != nil {
			return err
		}
		pendiente = valor
		ultimoCalculo = "β₁"
		return nil
	})

	ctx.Step(`^β₁ es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(pendiente, valor, 1e-9); err != nil {
			return fmt.Errorf("β₁: %w", err)
		}
		return nil
	})

	ctx.Step(`^β₁ = (-?[0-9.]+), X̄ = (-?[0-9.]+) y Ȳ = (-?[0-9.]+)$`, func(beta1, xbarra, ybarra float64) error {
		beta1Dado = beta1
		xbarraDada = xbarra
		ybarraDada = ybarra
		return nil
	})

	ctx.Step(`^el sistema calcula β₀ = Ȳ - β₁·X̄$`, func() error {
		intercepto = regresion.Intercepto(beta1Dado, xbarraDada, ybarraDada)
		ultimoCalculo = "β₀"
		return nil
	})

	ctx.Step(`^β₀ es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(intercepto, valor, 1e-9); err != nil {
			return fmt.Errorf("β₀: %w", err)
		}
		return nil
	})

	ctx.Step(`^se interpreta "([^"]+)"$`, func(esperada string) error {
		var obtenida string
		switch ultimoCalculo {
		case "β₁":
			obtenida = regresion.InterpretarPendiente(pendiente)
		case "β₀":
			obtenida = regresion.InterpretarIntercepto(intercepto)
		default:
			return fmt.Errorf("no se ha calculado β₁ ni β₀ antes de interpretar")
		}
		if obtenida != esperada {
			return fmt.Errorf("la interpretación fue %q y se esperaba %q", obtenida, esperada)
		}
		return nil
	})

	ctx.Step(`^cualquier conjunto de datos válido$`, func() error {
		// Datos con decimales para exigir precisión real de float64.
		var err error
		datos, err = regresion.NuevoConjunto(
			[]float64{1.5, 2.25, 3.75, 4.5},
			[]float64{2.1, 4.9, 6.3, 10.2},
		)
		if err != nil {
			return err
		}
		return datos.Validar()
	})

	ctx.Step(`^el sistema calcula los parámetros$`, func() error {
		var err error
		recta, err = regresion.CalcularRecta(regresion.CalcularDesviaciones(datos))
		return err
	})

	ctx.Step(`^usa aritmética de punto flotante de doble precisión \(double / float64\)$`, func() error {
		const epsilonEsperado = 2.220446049250313e-16 // 2^-52, épsilon de binary64
		epsilon := math.Nextafter(1, 2) - 1
		if epsilon != epsilonEsperado {
			return fmt.Errorf("float64 no tiene precisión doble IEEE 754: épsilon = %g", epsilon)
		}
		return nil
	})

	ctx.Step(`^el resultado difiere menos de 1e-9 del valor analítico$`, func() error {
		beta1Exacta, beta0Exacta, err := rectaAnalitica(datos)
		if err != nil {
			return err
		}
		beta1Analitica, _ := beta1Exacta.Float64()
		beta0Analitica, _ := beta0Exacta.Float64()

		if err := cerca(recta.Pendiente, beta1Analitica, 1e-9); err != nil {
			return fmt.Errorf("β₁: %w", err)
		}
		if err := cerca(recta.Intercepto, beta0Analitica, 1e-9); err != nil {
			return fmt.Errorf("β₀: %w", err)
		}
		return nil
	})
}

// rectaAnalitica calcula β₁ y β₀ con aritmética racional exacta (math/big.Rat)
// sobre los mismos valores de entrada, para usarlos como referencia en la
// comprobación de precisión numérica.
func rectaAnalitica(datos regresion.ConjuntoDatos) (*big.Rat, *big.Rat, error) {
	n := int64(datos.N())
	if n == 0 {
		return nil, nil, fmt.Errorf("el conjunto de datos está vacío")
	}

	sumaX, sumaY := new(big.Rat), new(big.Rat)
	for _, o := range datos.Observaciones {
		sumaX.Add(sumaX, floatARacional(o.X))
		sumaY.Add(sumaY, floatARacional(o.Y))
	}
	xbarra := new(big.Rat).Quo(sumaX, big.NewRat(n, 1))
	ybarra := new(big.Rat).Quo(sumaY, big.NewRat(n, 1))

	numerador, denominador := new(big.Rat), new(big.Rat)
	for _, o := range datos.Observaciones {
		dx := new(big.Rat).Sub(floatARacional(o.X), xbarra)
		dy := new(big.Rat).Sub(floatARacional(o.Y), ybarra)
		numerador.Add(numerador, new(big.Rat).Mul(dx, dy))
		denominador.Add(denominador, new(big.Rat).Mul(dx, dx))
	}
	if denominador.Sign() == 0 {
		return nil, nil, regresion.ErrVarianzaXNula
	}

	beta1 := new(big.Rat).Quo(numerador, denominador)
	beta0 := new(big.Rat).Sub(ybarra, new(big.Rat).Mul(beta1, xbarra))
	return beta1, beta0, nil
}

// floatARacional devuelve el número racional exacto que representa el float64.
// SetFloat64 devuelve nil solo para NaN o infinitos.
func floatARacional(valor float64) *big.Rat {
	r := new(big.Rat)
	if r.SetFloat64(valor) == nil {
		panic(fmt.Sprintf("no se puede convertir %v a racional", valor))
	}
	return r
}
