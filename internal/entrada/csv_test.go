package entrada

import (
	"errors"
	"strings"
	"testing"

	"github.com/Ritzoy16/CodeLAB-Laboratorio-10d-Chinchayhuara/internal/regresion"
)

func TestLeerCSVValido(t *testing.T) {
	contenido := "horas,nota\n1,3\n2,5\n"
	datos, err := LeerCSV(strings.NewReader(contenido))
	if err != nil {
		t.Fatalf("LeerCSV() devolvió error: %v", err)
	}
	if datos.N() != 2 {
		t.Fatalf("LeerCSV() leyó %d observaciones, se esperaban 2", datos.N())
	}
	esperada := regresion.Observacion{X: 1, Y: 3}
	if datos.Observaciones[0] != esperada {
		t.Errorf("primera observación = %+v, se esperaba %+v", datos.Observaciones[0], esperada)
	}
}

func TestLeerCSVIgnoraEspaciosYBOM(t *testing.T) {
	contenido := "\ufeff horas , nota \n 1 , 3 \n\n 2 , 5 \n"
	datos, err := LeerCSV(strings.NewReader(contenido))
	if err != nil {
		t.Fatalf("LeerCSV() devolvió error: %v", err)
	}
	if datos.N() != 2 {
		t.Fatalf("LeerCSV() leyó %d observaciones, se esperaban 2", datos.N())
	}
}

func TestLeerCSVValorNoNumerico(t *testing.T) {
	contenido := "horas,nota\n1,3\nabc,5\n"
	_, err := LeerCSV(strings.NewReader(contenido))
	var errCelda *ErrorCelda
	if !errors.As(err, &errCelda) {
		t.Fatalf("se esperaba *ErrorCelda y se obtuvo %v", err)
	}
	if errCelda.Fila != 3 || errCelda.Columna != "horas" || errCelda.Valor != "abc" {
		t.Errorf("ErrorCelda = %+v, se esperaba fila 3, columna horas, valor abc", errCelda)
	}
}

func TestLeerCSVCabeceraInvalida(t *testing.T) {
	_, err := LeerCSV(strings.NewReader("x,y\n1,2\n"))
	var errCabecera *ErrorCabecera
	if !errors.As(err, &errCabecera) {
		t.Fatalf("se esperaba *ErrorCabecera y se obtuvo %v", err)
	}
}

func TestLeerCSVColumnasDeMas(t *testing.T) {
	if _, err := LeerCSV(strings.NewReader("horas,nota\n1,3,9\n")); err == nil {
		t.Fatal("se esperaba error por cantidad de columnas")
	}
}

func TestLeerCSVArchivoVacio(t *testing.T) {
	datos, err := LeerCSV(strings.NewReader(""))
	if err != nil {
		t.Fatalf("LeerCSV() devolvió error: %v", err)
	}
	if datos.N() != 0 {
		t.Fatalf("LeerCSV() leyó %d observaciones, se esperaban 0", datos.N())
	}
}

func TestParsearLista(t *testing.T) {
	valores, err := ParsearLista("1, 2.5, -3", "--x")
	if err != nil {
		t.Fatalf("ParsearLista() devolvió error: %v", err)
	}
	esperados := []float64{1, 2.5, -3}
	if len(valores) != len(esperados) {
		t.Fatalf("ParsearLista() devolvió %d valores, se esperaban %d", len(valores), len(esperados))
	}
	for i := range esperados {
		if valores[i] != esperados[i] {
			t.Errorf("valor %d = %v, se esperaba %v", i, valores[i], esperados[i])
		}
	}
	if _, err := ParsearLista("1,abc", "--x"); err == nil {
		t.Fatal("se esperaba error con un valor no numérico")
	}
}
