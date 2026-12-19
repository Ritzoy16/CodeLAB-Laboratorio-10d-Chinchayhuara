# language: es
Característica: Promedios y desviaciones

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
