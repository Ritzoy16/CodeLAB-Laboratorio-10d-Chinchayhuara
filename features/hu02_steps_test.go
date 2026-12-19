package features

import (
	"fmt"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// registrarHU02 registra los pasos de la Historia de Usuario 02:
// cálculo de promedios y tabla de desviaciones (Paso 1).
func registrarHU02(ctx *godog.ScenarioContext) {
	var (
		datos regresion.ConjuntoDatos
		dv    regresion.Desviaciones
	)

	ctx.Step(`^los datos X = (\[[^\]]*\]) y Y = (\[[^\]]*\])$`, func(textoX, textoY string) error {
		xs, err := parsearLista(textoX)
		if err != nil {
			return err
		}
		ys, err := parsearLista(textoY)
		if err != nil {
			return err
		}
		datos, err = regresion.NuevoConjunto(xs, ys)
		if err != nil {
			return err
		}
		return datos.Validar()
	})

	ctx.Step(`^el sistema calcula los promedios$`, func() error {
		dv = regresion.CalcularDesviaciones(datos)
		return nil
	})

	ctx.Step(`^X̄ es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(dv.Xbarra, valor, 1e-9); err != nil {
			return fmt.Errorf("X̄: %w", err)
		}
		return nil
	})

	ctx.Step(`^Ȳ es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(dv.Ybarra, valor, 1e-9); err != nil {
			return fmt.Errorf("Ȳ: %w", err)
		}
		return nil
	})

	ctx.Step(`^X̄ = (-?[0-9.]+) y Ȳ = (-?[0-9.]+)$`, func(xbarra, ybarra float64) error {
		// El enunciado parte de X̄ = 2.5 y Ȳ = 6.0; el conjunto canónico
		// X = [1, 2, 3, 4], Y = [3, 5, 6, 10] es el que produce esos promedios.
		datos = datosCanonicos()
		dv = regresion.CalcularDesviaciones(datos)
		if err := cerca(dv.Xbarra, xbarra, 1e-9); err != nil {
			return fmt.Errorf("el conjunto canónico no tiene X̄ = %v: %w", xbarra, err)
		}
		if err := cerca(dv.Ybarra, ybarra, 1e-9); err != nil {
			return fmt.Errorf("el conjunto canónico no tiene Ȳ = %v: %w", ybarra, err)
		}
		return nil
	})

	ctx.Step(`^el sistema genera la tabla de desviaciones$`, func() error {
		dv = regresion.CalcularDesviaciones(datos)
		return nil
	})

	ctx.Step(`^la columna \(X-X̄\) contiene (\[[^\]]*\])$`, func(texto string) error {
		esperados, err := parsearLista(texto)
		if err != nil {
			return err
		}
		obtenidos := make([]float64, len(dv.Filas))
		for i, fila := range dv.Filas {
			obtenidos[i] = fila.DX
		}
		if err := compararLista(obtenidos, esperados, 1e-9); err != nil {
			return fmt.Errorf("columna (X-X̄): %w", err)
		}
		return nil
	})

	ctx.Step(`^la columna \(Y-Ȳ\) contiene (\[[^\]]*\])$`, func(texto string) error {
		esperados, err := parsearLista(texto)
		if err != nil {
			return err
		}
		obtenidos := make([]float64, len(dv.Filas))
		for i, fila := range dv.Filas {
			obtenidos[i] = fila.DY
		}
		if err := compararLista(obtenidos, esperados, 1e-9); err != nil {
			return fmt.Errorf("columna (Y-Ȳ): %w", err)
		}
		return nil
	})

	ctx.Step(`^Σ\(X-X̄\)\(Y-Ȳ\) es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(dv.SumaProductos, valor, 1e-9); err != nil {
			return fmt.Errorf("Σ(X-X̄)(Y-Ȳ): %w", err)
		}
		return nil
	})

	ctx.Step(`^Σ\(X-X̄\)² es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(dv.SumaCuadradosX, valor, 1e-9); err != nil {
			return fmt.Errorf("Σ(X-X̄)²: %w", err)
		}
		return nil
	})
}
