package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

// registrarHU05 registra los pasos de la Historia de Usuario 05:
// coeficiente de determinación R² (sección 4.5) e interpretación.
func registrarHU05(ctx *godog.ScenarioContext) {
	var (
		recta          regresion.Recta
		datos          regresion.ConjuntoDatos
		metricas       regresion.MetricasAjuste
		interpretacion string
		r2Dado         float64
		salida         string
		codigo         int
		usarCLI        bool
	)

	ctx.Step(`^los datos y la recta Ŷ = (-?[0-9.]+) \+ (-?[0-9.]+)·X$`, func(intercepto, pendiente float64) error {
		recta = regresion.Recta{Intercepto: intercepto, Pendiente: pendiente}
		datos = datosCanonicos()
		return nil
	})

	ctx.Step(`^el sistema calcula las métricas de ajuste$`, func() error {
		metricas = regresion.CalcularMetricas(recta, datos)
		return nil
	})

	ctx.Step(`^SCE es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(metricas.SCE, valor, 1e-9); err != nil {
			return fmt.Errorf("SCE: %w", err)
		}
		return nil
	})

	ctx.Step(`^SCT es (-?[0-9.]+)$`, func(valor float64) error {
		if err := cerca(metricas.SCT, valor, 1e-9); err != nil {
			return fmt.Errorf("SCT: %w", err)
		}
		return nil
	})

	ctx.Step(`^R² es (-?[0-9.]+) con tolerancia de ([0-9.eE+-]+)$`, func(valor, tolerancia float64) error {
		if !metricas.R2Definido {
			return fmt.Errorf("R² no está definido para estos datos")
		}
		if err := cerca(metricas.R2, valor, tolerancia); err != nil {
			return fmt.Errorf("R²: %w", err)
		}
		return nil
	})

	ctx.Step(`^R² = (-?[0-9.]+)$`, func(valor float64) error {
		r2Dado = valor
		return nil
	})

	ctx.Step(`^el sistema genera la interpretación$`, func() error {
		interpretacion = regresion.InterpretarR2(r2Dado)
		return nil
	})

	ctx.Step(`^indica que el modelo explica el ([0-9.]+) % de la variación de las notas$`, func(porcentaje float64) error {
		esperado := fmt.Sprintf("el modelo explica el %.1f %% de la variación de las notas", porcentaje)
		if !strings.Contains(strings.ToLower(interpretacion), strings.ToLower(esperado)) {
			return fmt.Errorf("la interpretación %q no indica que el modelo explique el %.1f %% de la variación de las notas",
				interpretacion, porcentaje)
		}
		return nil
	})

	ctx.Step(`^que el ([0-9.]+) % restante se debe a otros factores$`, func(porcentaje float64) error {
		esperado := fmt.Sprintf("el %.1f %% restante se debe a otros factores", porcentaje)
		if !strings.Contains(strings.ToLower(interpretacion), strings.ToLower(esperado)) {
			return fmt.Errorf("la interpretación %q no indica que el %.1f %% restante se debe a otros factores",
				interpretacion, porcentaje)
		}
		return nil
	})

	ctx.Step(`^un conjunto de puntos perfectamente colineales$`, func() error {
		var err error
		datos, err = regresion.NuevoConjunto([]float64{1, 2, 3}, []float64{2, 4, 6})
		if err != nil {
			return err
		}
		recta, err = regresion.CalcularRecta(regresion.CalcularDesviaciones(datos))
		usarCLI = false
		return err
	})

	ctx.Step(`^que todos los valores de Y son iguales \(SCT = 0\)$`, func() error {
		var err error
		datos, err = regresion.NuevoConjunto([]float64{1, 2, 3}, []float64{5, 5, 5})
		if err != nil {
			return err
		}
		recta, err = regresion.CalcularRecta(regresion.CalcularDesviaciones(datos))
		if err != nil {
			return err
		}
		// El escenario comprueba el mensaje que informa el sistema por CLI.
		usarCLI = true
		return nil
	})

	ctx.Step(`^el sistema calcula R²$`, func() error {
		if usarCLI {
			salida, codigo = ejecutarCLI("--x", listaCLI(datos.Xs()), "--y", listaCLI(datos.Ys()))
			if codigo != 0 {
				return fmt.Errorf("el comando terminó con código %d:\n%s", codigo, salida)
			}
		}
		metricas = regresion.CalcularMetricas(recta, datos)
		return nil
	})

	ctx.Step(`^R² es (-?[0-9.]+)$`, func(valor float64) error {
		if !metricas.R2Definido {
			return fmt.Errorf("R² no está definido para estos datos")
		}
		if err := cerca(metricas.R2, valor, 1e-9); err != nil {
			return fmt.Errorf("R²: %w", err)
		}
		return nil
	})

	ctx.Step(`^informa "([^"]+)"$`, func(texto string) error {
		if !strings.Contains(salida, texto) {
			return fmt.Errorf("se esperaba el mensaje %q en la salida:\n%s", texto, salida)
		}
		return nil
	})
}
