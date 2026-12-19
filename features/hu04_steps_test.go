package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// registrarHU04 registra los pasos de la Historia de Usuario 04:
// predicciones y error cuadrático por observación (Paso 4).
func registrarHU04(ctx *godog.ScenarioContext) {
	var (
		recta        regresion.Recta
		datos        regresion.ConjuntoDatos
		predicciones []regresion.Prediccion
		salida       string
		codigo       int
	)

	ctx.Step(`^la recta Ŷ = (-?[0-9.]+) \+ (-?[0-9.]+)·X$`, func(intercepto, pendiente float64) error {
		recta = regresion.Recta{Intercepto: intercepto, Pendiente: pendiente}
		// Las Y observadas de los escenarios son las del conjunto canónico
		// (3, 5, 6, 10), que junto con X = [1, 2, 3, 4] produce los errores
		// indicados en el enunciado.
		datos = datosCanonicos()
		return nil
	})

	ctx.Step(`^el sistema predice para X = (\[[^\]]*\])$`, func(texto string) error {
		xs, err := parsearLista(texto)
		if err != nil {
			return err
		}
		ys := datos.Ys()
		if len(xs) != len(ys) {
			return fmt.Errorf("el paso espera %d valores de X (los del conjunto canónico) y recibió %d", len(ys), len(xs))
		}
		datos, err = regresion.NuevoConjunto(xs, ys)
		if err != nil {
			return err
		}
		predicciones = regresion.Evaluar(recta, datos)
		return nil
	})

	ctx.Step(`^las predicciones son (\[[^\]]*\])$`, func(texto string) error {
		esperadas, err := parsearLista(texto)
		if err != nil {
			return err
		}
		obtenidas := make([]float64, len(predicciones))
		for i, p := range predicciones {
			obtenidas[i] = p.YEstimada
		}
		if err := compararLista(obtenidas, esperadas, 1e-9); err != nil {
			return fmt.Errorf("predicciones: %w", err)
		}
		return nil
	})

	ctx.Step(`^los errores \(Y-Ŷ\) son (\[[^\]]*\])$`, func(texto string) error {
		esperados, err := parsearLista(texto)
		if err != nil {
			return err
		}
		obtenidos := make([]float64, len(predicciones))
		for i, p := range predicciones {
			obtenidos[i] = p.Error
		}
		if err := compararLista(obtenidos, esperados, 1e-9); err != nil {
			return fmt.Errorf("errores (Y-Ŷ): %w", err)
		}
		return nil
	})

	ctx.Step(`^los errores al cuadrado son (\[[^\]]*\])$`, func(texto string) error {
		esperados, err := parsearLista(texto)
		if err != nil {
			return err
		}
		obtenidos := make([]float64, len(predicciones))
		for i, p := range predicciones {
			obtenidos[i] = p.ErrorCuadrado
		}
		if err := compararLista(obtenidos, esperados, 1e-9); err != nil {
			return fmt.Errorf("errores al cuadrado: %w", err)
		}
		return nil
	})

	ctx.Step(`^la suma de errores \(Y-Ŷ\) es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(regresion.SumaErrores(predicciones), valor, 1e-9); err != nil {
			return fmt.Errorf("Σ(Y-Ŷ): %w", err)
		}
		return nil
	})

	ctx.Step(`^el usuario solicita predecir con X = (-?[0-9.]+)$`, func(x float64) error {
		canonicos := datosCanonicos()
		salida, codigo = ejecutarCLI(
			"--x", listaCLI(canonicos.Xs()),
			"--y", listaCLI(canonicos.Ys()),
			"--predict", regresion.FormatearNumero(x),
		)
		return nil
	})

	ctx.Step(`^el sistema retorna (-?[0-9.]+)$`, func(valor float64) error {
		if codigo != 0 {
			return fmt.Errorf("el comando terminó con código %d:\n%s", codigo, salida)
		}
		esperado := fmt.Sprintf("Ŷ = %s", regresion.FormatearNumero(valor))
		if !strings.Contains(salida, esperado) {
			return fmt.Errorf("se esperaba %q en la salida:\n%s", esperado, salida)
		}
		return nil
	})
}
