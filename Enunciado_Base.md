# Diseño en Gramática Gherkin.

## Ámbito 1: Aplicación con lenguajes de programación (C++ / Go / Rust)

**Épica E1:** Como docente, quiero una aplicación compilada que calcule determinísticamente una regresión lineal por MCO, para obtener resultados exactos, reproducibles y auditables.

---

## HU-01: Carga de datos

Como desarrollador, quiero ingresar pares (horas, nota) por CLI o archivo CSV, para analizar la relación entre estudio y rendimiento.

```gherkin
# language: es
Caracteristica: Carga de datos para regresión lineal

  Escenario: Carga exitosa desde CSV
    Dado un archivo "estudiantes.csv" con 4 filas y columnas "horas,nota"
    Cuando el usuario ejecuta "regresion --input estudiantes.csv"
    Entonces el sistema carga n = 4 observaciones
    Y muestra la tabla de datos cargados

  Escenario: Datos insuficientes
    Dado un archivo CSV con solo 1 observación
    Cuando el usuario ejecuta la aplicación
    Entonces el sistema muestra "Se requieren al menos 2 observaciones"
    Y termina con código de salida distinto de 0

  Escenario: Valores no numéricos
    Dado un archivo CSV con el valor "abc" en la columna "horas"
    Cuando el usuario ejecuta la aplicación
    Entonces el sistema reporta la fila y columna inválida
    Y no realiza ningún cálculo

  Escenario: Varianza nula en X
    Dado un conjunto de datos donde todos los valores de X son iguales
    Cuando el usuario ejecuta la aplicación
    Entonces el sistema informa "Σ(X-X̄)² = 0, no se puede calcular la pendiente"
```

---

## HU-02: Cálculo de promedios y diferencias (Paso 1)

Como desarrollador de ML, quiero ver los promedios y las diferencias respecto a la media, para entender cómo la recta pasa por el centro de la nube de puntos.

```gherkin
# language: es
Caracteristica: Promedios y desviaciones

  Escenario: Cálculo de promedios
    Dado los datos X = [1, 2, 3, 4] y Y = [3, 5, 6, 10]
    Cuando el sistema calcula los promedios
    Entonces X̄ es 2.5
    Y Ȳ es 6.0

  Escenario: Tabla de diferencias
    Dado X̄ = 2.5 y Ȳ = 6.0
    Cuando el sistema genera la tabla de desviaciones
    Entonces la columna (X-X̄) contiene [-1.5, -0.5, 0.5, 1.5]
    Y la columna (Y-Ȳ) contiene [-3, -1, 0, 4]
    Y Σ(X-X̄)(Y-Ȳ) es 11
    Y Σ(X-X̄)² es 5
```

---

## HU-03: Cálculo de pendiente e intercepto (Pasos 2 y 3)

Como desarrollador, quiero obtener β₁ y β₀ con la fórmula de MCO, para construir la recta de mejor ajuste.

```gherkin
# language: es
Caracteristica: Estimación de parámetros por MCO

  Escenario: Cálculo de la pendiente
    Dado Σ(X-X̄)(Y-Ȳ) = 11 y Σ(X-X̄)² = 5
    Cuando el sistema calcula β₁
    Entonces β₁ es 2.2
    Y se interpreta "por cada hora de estudio, la nota aumenta en promedio 2.2 puntos"

  Escenario: Cálculo del intercepto
    Dado β₁ = 2.2, X̄ = 2.5 y Ȳ = 6.0
    Cuando el sistema calcula β₀ = Ȳ - β₁·X̄
    Entonces β₀ es 0.5
    Y se interpreta "con 0 horas de estudio, la nota estimada es 0.5"

  Escenario: Precisión numérica
    Dado cualquier conjunto de datos válido
    Cuando el sistema calcula los parámetros
    Entonces usa aritmética de punto flotante de doble precisión (double / float64)
    Y el resultado difiere menos de 1e-9 del valor analítico
```

---

## HU-04: Predicciones y error (Paso 4)

Como analista, quiero ver la predicción y el error cuadrático de cada observación, para evaluar el ajuste punto por punto.

```gherkin
# language: es
Caracteristica: Predicción y error cuadrático

  Escenario: Predicciones sobre los datos de entrenamiento
    Dado la recta Ŷ = 0.5 + 2.2·X
    Cuando el sistema predice para X = [1, 2, 3, 4]
    Entonces las predicciones son [2.7, 4.9, 7.1, 9.3]
    Y los errores (Y-Ŷ) son [0.3, 0.1, -1.1, 0.7]
    Y los errores al cuadrado son [0.09, 0.01, 1.21, 0.49]
    Y la suma de errores (Y-Ŷ) es 0

  Escenario: Predicción para un valor nuevo
    Dado la recta Ŷ = 0.5 + 2.2·X
    Cuando el usuario solicita predecir con X = 5
    Entonces el sistema retorna 11.5
```

---

## HU-05: Coeficiente de determinación R² (Sección 4.5)

Como docente, quiero calcular SCE, SCT y R², para saber qué porcentaje de la variabilidad de las notas explica la recta.

```gherkin
# language: es
Caracteristica: Coeficiente de determinación

  Escenario: Cálculo de SCE, SCT y R²
    Dado los datos y la recta Ŷ = 0.5 + 2.2·X
    Cuando el sistema calcula las métricas de ajuste
    Entonces SCE es 1.80
    Y SCT es 26
    Y R² es 0.9308 con tolerancia de 0.0001

  Escenario: Interpretación del R²
    Dado R² = 0.9308
    Cuando el sistema genera la interpretación
    Entonces indica que el modelo explica el 93.1 % de la variación de las notas
    Y que el 6.9 % restante se debe a otros factores

  Escenario: Ajuste perfecto
    Dado un conjunto de puntos perfectamente colineales
    Cuando el sistema calcula R²
    Entonces R² es 1.0
    Y SCE es 0

  Escenario: Variable Y constante
    Dado que todos los valores de Y son iguales (SCT = 0)
    Cuando el sistema calcula R²
    Entonces informa "R² no definido (SCT = 0)"
```