# language: es
Característica: Estimación de parámetros por MCO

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
