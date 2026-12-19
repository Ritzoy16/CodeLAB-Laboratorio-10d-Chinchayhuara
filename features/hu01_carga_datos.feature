# language: es
Característica: Carga de datos para regresión lineal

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
