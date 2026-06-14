package main

import "testing"

func TestInsertarArbolVacio(t *testing.T) {
	// caso límite: árbol nil
	resultado := Insertar(nil, 3.5, Pelicula{id: 1, titulo: "Test", promedio: 3.5})
	if resultado == nil {
		t.Errorf("No deberia retornar nil")
	}
}

func TestConsultaRango(t *testing.T) {
	var raiz *NodoAVL
	raiz = Insertar(raiz, 3.0, Pelicula{id: 1, titulo: "Pelicula A", promedio: 3.0})
	raiz = Insertar(raiz, 4.0, Pelicula{id: 2, titulo: "Pelicula B", promedio: 4.0})
	raiz = Insertar(raiz, 5.0, Pelicula{id: 3, titulo: "Pelicula C", promedio: 5.0})

	// busca entre 3.5 y 4.5, solo debería encontrar Pelicula B
	resultados := ConsultaRango(raiz, 3.5, 4.5)
	if len(resultados) != 1 {
		t.Errorf("Esperaba 1 resultado, obtuve %d", len(resultados))
	}
}
func BenchmarkInsertar(b *testing.B) {
	var raiz *NodoAVL
	p := Pelicula{id: 1, titulo: "Test", promedio: 3.5}
	for i := 0; i < b.N; i++ {
		raiz = Insertar(raiz, float64(i), p)
	}
	_ = raiz
}

func BenchmarkConsultaRango(b *testing.B) {
	var raiz *NodoAVL
	for i := 0; i < 1000; i++ {
		p := Pelicula{id: i, titulo: "Test", promedio: float64(i) / 200}
		raiz = Insertar(raiz, p.promedio, p)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ConsultaRango(raiz, 2.0, 4.0)
	}
}
