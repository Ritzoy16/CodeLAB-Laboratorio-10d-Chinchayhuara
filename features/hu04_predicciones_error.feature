# language: es
Característica: Predicción y error cuadrático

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
