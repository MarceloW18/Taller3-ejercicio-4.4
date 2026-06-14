# Informe de Performance — Ejercicio 4.4 AVL

## Entorno de medición
- CPU: AMD Ryzen 5 8500G w/ Radeon 740M Graphics
- SO: Windows
- Go: 1.26.1
- Dataset: MovieLens 100K (1682 películas)

## Resultados de benchmarks

| Operación | Iteraciones | Tiempo/op | Memoria/op |
|---|---|---|---|
| Insertar | 7.055.469 | 181.5 ns | 96 B |
| ConsultaRango | 10.000 | 112.387 ns | 233.536 B |

## Análisis de complejidad

### Insertar
- Complejidad teórica: O(log n)
- Con 1682 nodos el árbol tiene altura 11
- log₂(1682) ≈ 10.7 → coincide con la altura real ✓

### ConsultaRango
- Complejidad teórica: O(log n + k) donde k = resultados encontrados
- Poda subárboles fuera del rango sin recorrerlos

## Conclusión
El AVL mantiene altura logarítmica incluso con datos desordenados,
garantizando O(log n) en inserción y búsqueda.