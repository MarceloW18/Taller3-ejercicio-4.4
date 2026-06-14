# Taller 3 — Árbol AVL con consultas por rango

## Descripción
Implementación de un árbol AVL en Go que indexa películas 
del dataset MovieLens por rating promedio y permite 
consultas por rango eficientes.

## Dataset
MovieLens 100K — https://grouplens.org/datasets/movielens/
Archivos utilizados: u.item y u.data

## Cómo ejecutar
```bash
go run main.go
```

## Cómo correr los tests
```bash
go test ./...
```

## Cómo correr los benchmarks
```bash
go test -bench=Benchmark -benchmem
```

## Estructura del proyecto
- main.go — código principal
- avl_test.go — pruebas unitarias y benchmarks
- informe_performance.md — análisis de rendimiento
- diagramas/ — diagramas de funciones

## Uso de IA
Se utilizó Claude (Anthropic) como asistente de aprendizaje 
para guiar el desarrollo paso a paso, explicando cada concepto. 
El código fue comprendido y validado por el autor durante el proceso.