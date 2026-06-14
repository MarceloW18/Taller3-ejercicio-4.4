package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Pelicula struct {
	id       int
	titulo   string
	promedio float64
}
type NodoAVL struct {
	clave float64
	datos []Pelicula
	alt   int
	izq   *NodoAVL
	der   *NodoAVL
}

func Altura(n *NodoAVL) int {
	if n == nil {
		return -1
	}
	return n.alt
}
func factorBalance(n *NodoAVL) int {
	return Altura(n.izq) - Altura(n.der)
}
func actualizarAltura(n *NodoAVL) {
	izq := Altura(n.izq)
	der := Altura(n.der)
	if izq > der {
		n.alt = 1 + izq
	} else {
		n.alt = 1 + der
	}
}
func rotarDer(y *NodoAVL) *NodoAVL {
	x := y.izq
	t2 := x.der
	x.der = y
	y.izq = t2
	actualizarAltura(y)
	actualizarAltura(x)
	return x
}
func rotarIzq(x *NodoAVL) *NodoAVL {
	y := x.der
	t2 := y.izq
	y.izq = x
	x.der = t2
	actualizarAltura(x)
	actualizarAltura(y)

	return y
}
func balancear(n *NodoAVL) *NodoAVL {
	actualizarAltura(n)
	fb := factorBalance(n)

	// caso LL - rota derecha
	if fb > 1 && factorBalance(n.izq) >= 0 {
		return rotarDer(n)
	}
	// caso LR - dos rotaciones
	if fb > 1 && factorBalance(n.izq) < 0 {
		n.izq = rotarIzq(n.izq)
		return rotarDer(n)
	}
	// caso RR - rota izquierda
	if fb < -1 && factorBalance(n.der) <= 0 {
		return rotarIzq(n)
	}
	// caso RL - dos rotaciones
	if fb < -1 && factorBalance(n.der) > 0 {
		n.der = rotarDer(n.der)
		return rotarIzq(n)
	}
	return n
}
func Insertar(raiz *NodoAVL, clave float64, dato Pelicula) *NodoAVL {
	// caso base: nodo vacío, creamos el nodo aquí
	if raiz == nil {
		return &NodoAVL{
			clave: clave,
			datos: []Pelicula{dato},
			alt:   0,
		}
	}

	// si la clave es menor, baja por la izquierda
	if clave < raiz.clave {
		raiz.izq = Insertar(raiz.izq, clave, dato)

		// si la clave es mayor, baja por la derecha
	} else if clave > raiz.clave {
		raiz.der = Insertar(raiz.der, clave, dato)

		// si la clave es igual, agrega la película al mismo nodo
	} else {
		raiz.datos = append(raiz.datos, dato)
	}

	// balancea el árbol antes de retornar
	return balancear(raiz)
}
func ConsultaRango(raiz *NodoAVL, a, b float64) []Pelicula {
	if raiz == nil {
		return []Pelicula{}
	}

	resultado := []Pelicula{}

	if raiz.clave > a {
		resultado = append(resultado, ConsultaRango(raiz.izq, a, b)...)
	}

	if raiz.clave >= a && raiz.clave <= b {
		resultado = append(resultado, raiz.datos...)
	}

	if raiz.clave < b {
		resultado = append(resultado, ConsultaRango(raiz.der, a, b)...)
	}

	return resultado
}
func main() {
	archivo, err := os.Open(`C:\Users\Marcelo\Documents\BASE DE DATOS ACTIVIDAD TALLER 3 GO\ml-100k\u.item`)
	if err != nil {
		fmt.Println("Error al abrir u.item:", err)
		return
	}
	defer archivo.Close()

	archivo2, err := os.Open(`C:\Users\Marcelo\Documents\BASE DE DATOS ACTIVIDAD TALLER 3 GO\ml-100k\u.data`)
	if err != nil {
		fmt.Println("Error al abrir u.data:", err)
		return
	}
	defer archivo2.Close()
	fmt.Println("Archivo abierto correctamente")
	scanner := bufio.NewScanner(archivo)
	peliculas := make(map[int]string)
	for scanner.Scan() {
		linea := scanner.Text()
		partes := strings.Split(linea, "|")
		id, err := strconv.Atoi(partes[0])
		if err != nil {
			continue
		}
		peliculas[id] = partes[1]
	}
	fmt.Println("Total peliculas:", len(peliculas))
	scanner2 := bufio.NewScanner(archivo2)
	sumas := make(map[int]float64)
	conteos := make(map[int]int)
	for scanner2.Scan() {
		linea := scanner2.Text()
		partes := strings.Split(linea, "\t")
		movieID, err := strconv.Atoi(partes[1])
		if err != nil {
			continue
		}
		rating, err := strconv.ParseFloat(partes[2], 64)
		if err != nil {
			continue
		}
		sumas[movieID] += rating
		conteos[movieID]++
	}
	promedios := make(map[int]float64)
	for id, suma := range sumas {
		promedios[id] = suma / float64(conteos[id])
	}
	listaPeliculas := []Pelicula{}
	for id, titulo := range peliculas {
		listaPeliculas = append(listaPeliculas, Pelicula{
			id:       id,
			titulo:   titulo,
			promedio: promedios[id],
		})
	}
	fmt.Println("Total con promedio:", len(listaPeliculas))
	var raizAVL *NodoAVL
	for _, pelicula := range listaPeliculas {
		raizAVL = Insertar(raizAVL, pelicula.promedio, pelicula)
	}
	fmt.Println("AVL construido. Altura:", Altura(raizAVL))
	fmt.Println("\nPeliculas con rating entre 4.5 y 5.0:")
	resultados := ConsultaRango(raizAVL, 4.5, 5.0)
	fmt.Println("Total encontradas:", len(resultados))
	for _, p := range resultados {
		fmt.Printf("  %s - %.2f\n", p.titulo, p.promedio)
	}
}
