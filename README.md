# Regresión lineal por MCO — CLI en Go con BDD

Aplicación de línea de comandos escrita en **Go** que calcula, de forma
determinista y auditable, una **regresión lineal por mínimos cuadrados ordinarios** (MCO) sobre pares `(horas de estudio, nota)`.

El programa muestra el ajuste paso a paso: datos cargados, promedios,
tabla de desviaciones, pendiente β₁ e intercepto β₀ con sus
interpretaciones, recta de ajuste, predicciones con sus errores
cuadráticos, y el coeficiente de determinación R² con su lectura.

El comportamiento está especificado con **BDD**: cada Historia de Usuario
del documento [`Enunciado_Base.md`](Enunciado_Base.md) está escrita como
escenario Gherkin en `features/` y ejecutada con [godog](https://github.com/cucumber/godog)
(el framework Cucumber para Go). La aplicación compilada no depende de
librerías externas (solo la biblioteca estándar de Go); godog se usa
únicamente para las pruebas.

## Historias de usuario

| Historia | Escenarios Gherkin | Qué cubre |
|---|---|---|
| HU-01 | `features/hu01_carga_datos.feature` | Carga de datos por CSV o CLI, validaciones: mínimo 2 observaciones, valores no numéricos (fila y columna), varianza nula en X |
| HU-02 | `features/hu02_promedios_desviaciones.feature` | Promedios X̄, Ȳ y tabla de desviaciones (X-X̄), (Y-Ȳ), Σ(X-X̄)(Y-Ȳ), Σ(X-X̄)² |
| HU-03 | `features/hu03_parametros_mco.feature` | Pendiente β₁, intercepto β₀, interpretaciones y precisión `float64` |
| HU-04 | `features/hu04_predicciones_error.feature` | Predicciones Ŷ, errores (Y-Ŷ), errores al cuadrado y predicción de valores nuevos |
| HU-05 | `features/hu05_coeficiente_determinacion.feature` | SCE, SCT, R², interpretación del R², ajuste perfecto y Y constante (SCT = 0) |

## Estructura del proyecto

```
.
├── Enunciado_Base.md            # Enunciado con las historias de usuario en Gherkin
├── Makefile                     # Atajos: build, test, vet, fmt, clean
├── go.mod / go.sum
├── cmd/
│   └── regresion/
│       └── main.go              # Punto de entrada del binario
├── ejemplos/
│   └── estudiantes.csv          # CSV de ejemplo con cabecera horas,nota
├── features/                    # Especificación BDD (Gherkin) y sus pasos
│   ├── hu01_carga_datos.feature
│   ├── hu02_promedios_desviaciones.feature
│   ├── hu03_parametros_mco.feature
│   ├── hu04_predicciones_error.feature
│   ├── hu05_coeficiente_determinacion.feature
│   ├── suite_test.go            # TestSuite de godog ejecutado por `go test`
│   ├── hu01_steps_test.go ... hu05_steps_test.go
│   └── soporte_test.go          # Utilidades compartidas por los pasos
└── internal/
    ├── regresion/               # Dominio puro (sin E/S)
    │   ├── datos.go             # Observacion, ConjuntoDatos, Validar
    │   ├── formato.go           # FormatearNumero
    │   ├── promedio.go          # Promedio, Desviaciones, FilaDesviacion
    │   ├── mco.go               # Recta, Pendiente, Intercepto, Interpretar*
    │   ├── prediccion.go        # Evaluar, Prediccion, SumaErrores...
    │   └── determinacion.go     # MetricasAjuste (SCE, SCT, R²), InterpretarR2
    ├── entrada/                 # Lectura de CSV y listas de --x / --y
    │   ├── csv.go
    │   └── listas.go
    └── cli/                     # Flags, orquestación y formato de salida
        ├── cli.go
        └── formato.go
```

## Requisitos

- **Go 1.22 o superior** (probado con `go1.27`).
- Sin dependencias externas para compilar o ejecutar la aplicación.
- Las pruebas BDD usan `github.com/cucumber/godog v0.16.0`, que se descarga
  automáticamente con `go test` (se necesita acceso al proxy de módulos la
  primera vez).

## Compilación

Desde la raíz del repositorio:

```bash
go build -o bin/regresion ./cmd/regresion
```

o con el Makefile:

```bash
make build
```

En ambos casos se genera el ejecutable `bin/regresion`.

## Ejecución

### Datos de entrada

Se puede ingresar los pares `(horas, nota)` de dos formas:

1. **Archivo CSV** con cabecera obligatoria `horas,nota`:

   ```csv
   horas,nota
   1,3
   2,5
   3,6
   4,10
   ```

2. **Listas por línea de comandos**: `--x` para las horas y `--y` para las
   notas, separadas por comas y con la misma cantidad de valores.

### Opciones

| Opción | Descripción |
|---|---|
| `-i, --input <archivo>` | Lee los datos de un archivo CSV con cabecera `horas,nota` |
| `--x <a,b,c>` | Valores de X (horas) para entrada por CLI; requiere `--y` |
| `--y <a,b,c>` | Valores de Y (nota) para entrada por CLI; requiere `--x` |
| `-p, --predict <v,...>` | Predice Ŷ para uno o más valores de X (separados por comas) |
| `-h, --help` | Muestra la ayuda |

`--input` no puede combinarse con `--x`/`--y`.

### Ejemplos

```bash
# 1) Desde un archivo CSV
./bin/regresion --input ejemplos/estudiantes.csv

# 2) Desde valores por línea de comandos
./bin/regresion --x 1,2,3,4 --y 3,5,6,10

# 3) Predicción de un valor nuevo
./bin/regresion --input ejemplos/estudiantes.csv --predict 5

# 4) Predicción con lista manual
./bin/regresion --x 1,2,3,4 --y 3,5,6,10 --predict 5

```

Salida del primer ejemplo:

```text
Datos cargados: n = 4 observaciones

  #  horas  nota
  1      1     3
  2      2     5
  3      3     6
  4      4    10

Paso 1: promedios
  X̄ = 2.5
  Ȳ = 6

Paso 1: tabla de desviaciones
  #  X   Y  X-X̄  Y-Ȳ  (X-X̄)(Y-Ȳ)  (X-X̄)²
  1  1   3  -1.5   -3          4.5     2.25
  2  2   5  -0.5   -1          0.5     0.25
  3  3   6   0.5    0            0     0.25
  4  4  10   1.5    4            6     2.25
  Σ(X-X̄)(Y-Ȳ) = 11
  Σ(X-X̄)² = 5

Paso 2: pendiente (β₁)
  β₁ = 2.2
  por cada hora de estudio, la nota aumenta en promedio 2.2 puntos

Paso 3: intercepto (β₀)
  β₀ = 0.5
  con 0 horas de estudio, la nota estimada es 0.5

Recta de ajuste:
  Ŷ = 0.5 + 2.2·X

Paso 4: predicciones y errores
  #  X   Y    Ŷ   Y-Ŷ  (Y-Ŷ)²
  1  1   3  2.7   0.3    0.09
  2  2   5  4.9   0.1    0.01
  3  3   6  7.1  -1.1    1.21
  4  4  10  9.3   0.7    0.49
  Σ(Y-Ŷ) = 0
  SCE = Σ(Y-Ŷ)² = 1.8

Coeficiente de determinación
  SCE = 1.8
  SCT = 26
  R² = 0.9308
  El modelo explica el 93.1 % de la variación de las notas; el 6.9 % restante se debe a otros factores
```

Con `--predict 5` se añade al final:

```text
Predicción para nuevos valores:
  Para X = 5: Ŷ = 11.5
```

Si todos los valores de Y son iguales (SCT = 0) el programa sigue mostrando
el ajuste y, en lugar del R², informa:

```text
  R² no definido (SCT = 0)
```

### Errores y códigos de salida

| Código | Significado |
|---|---|
| `0` | Ejecución correcta |
| `1` | Error de datos: archivo ilegible, CSV inválido, menos de 2 observaciones, valor no numérico, varianza nula en X |
| `2` | Error de uso: opción desconocida, falta `--input` o `--x`/`--y`, `--x` sin `--y`, etc. |

Ejemplos de mensajes:

```text
error: Se requieren al menos 2 observaciones
error: estudiantes.csv: valor no numérico "abc" en la fila 3, columna "horas"
error: Σ(X-X̄)² = 0, no se puede calcular la pendiente
```

Cuando hay un valor no numérico el programa lo reporta indicando la fila
(la cabecera es la fila 1) y la columna, y no realiza ningún cálculo.

## Pruebas

La especificación ejecutable está en `features/*.feature`. Los pasos de
cada escenario están implementados en `features/huXX_steps_test.go`.

```bash
# Toda la suite (BDD + pruebas unitarias)
go test ./...

# Solo la suite BDD, con el reporte detallado de godog
go test ./features -v

# Atajo
make test
```

La suite BDD cubre los 15 escenarios del enunciado:

```text
15 scenarios (15 passed)
62 steps (62 passed)
```

Los escenarios que describen invocaciones o mensajes de la aplicación
(`Cuando el usuario ejecuta ...`, `el sistema muestra/informa ...`, códigos
de salida) ejecutan la CLI real a través de `internal/cli`; los escenarios
de cálculo e interpretación llaman directamente a la capa de dominio
`internal/regresion`. La comprobación de precisión numérica de HU-03
compara el resultado `float64` contra el valor analítico exacto calculado
con aritmética racional (`math/big.Rat`).

Además hay pruebas unitarias puntuales en `internal/regresion/formato_test.go`
y `internal/entrada/csv_test.go` (formateo de números y lectura de CSV).
