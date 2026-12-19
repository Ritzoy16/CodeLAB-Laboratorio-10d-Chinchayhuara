package cli

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// escribirTabla escribe una tabla alineada por columnas. La primera fila es
// la cabecera y las celdas se alinean a la derecha, lo que facilita la
// lectura de columnas numéricas.
func escribirTabla(salida io.Writer, cabecera []string, filas [][]string) {
	tw := tabwriter.NewWriter(salida, 0, 0, 2, ' ', tabwriter.AlignRight)
	escribirFila := func(celdas []string) {
		for _, celda := range celdas {
			fmt.Fprintf(tw, "%s\t", celda)
		}
		fmt.Fprintln(tw)
	}
	escribirFila(cabecera)
	for _, fila := range filas {
		escribirFila(fila)
	}
	_ = tw.Flush()
}
