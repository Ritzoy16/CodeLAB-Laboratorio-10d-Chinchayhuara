# language: es
Característica: Coeficiente de determinación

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
