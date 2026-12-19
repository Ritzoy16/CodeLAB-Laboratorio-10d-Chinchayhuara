// Package features contiene la suite BDD (godog) que ejecuta los archivos
// .feature del enunciado contra la aplicación.
package features

import (
	"testing"

	"github.com/cucumber/godog"
)

// TestFeatures ejecuta todos los escenarios Gherkin de la carpeta features.
func TestFeatures(t *testing.T) {
	opciones := &godog.Options{
		Paths:    []string{"."},
		Format:   "pretty",
		Strict:   true,
		NoColors: true,
		TestingT: t,
	}
	suite := godog.TestSuite{
		Name:                "regresion-mco",
		ScenarioInitializer: inicializarEscenario,
		Options:             opciones,
	}
	if estado := suite.Run(); estado != 0 {
		t.Fatalf("la suite BDD terminó con estado %d", estado)
	}
}
