package assigns

import (
	h "tdas/heap"
)

// parcial 2 1R 23/06/2025

// 1. Implementar una primitiva eliminarColisiones(clave K) []K para el hash, que elimine del hash todas las claves que colisionen con la clave pasada por parámetro en el estado actual (sin eliminar dicha clave del diccionario, si se encuentra), y devuelva dichas claves. Implementar tanto para el hash abierto como para el hash cerrado. Si no se implementa para alguno, el ejercicio no estará aprobable. Indicar y justificar la complejidad de la primitiva para ambos casos.

func (h *hashCerrado[K, V]) eliminarColisiones(clave K) []K {
	keys := make([]K, 0)
	if h.capacity == 0 {
		return keys
	}
	hash := hashAny(clave, h.capacity)
	i := hash
	for {
		elem := &h.table[i]
		if elem.state == EMPTY {
			break
		}
		if elem.state == OCCUPIED && !h.equal(clave, elem.key) {
			keys = append(keys, elem.key)
			elem.state = DELETED
			h.occupied--
			h.erased++
		}
		i = (i + 1) % h.capacity
		if i == hash {
			break
		}
	}
	// redimension si es necesario
	return keys
}

func (h *openHash[K, V]) eliminarColisiones(clave K) []K {
	res := make([]K, 0)
	i := hashAny(clave, h.capacity)
	for iter := h.table[i].Iterador(); iter.HaySiguiente(); {
		el := iter.VerActual()
		if !h.equal(el.key, clave) {
			res = append(res, iter.Borrar().key)
			h.pairs--
		} else {
			iter.Siguiente()
		}
	}
	return res
}

// 3. Implementar una función mejoresPromedios(alumnos []Alumno, k int) Lista[Alumno] que, dado un arre- glo de Alumnos y un valor entero k, nos devuelva una lista de los k alumnos de mayor promedio (ordenada de mayor a menor). Indicar y justificar la complejidad del algoritmo implementado.
type Alumno struct {
	Name   string
	Pad    int
	Grades []int
}

func mean(arr []int) float64 {
	sum := 0
	for _, n := range arr {
		sum += n
	}
	return float64(sum) / float64(len(arr))
}

func MejoresPromedios(alumnos []Alumno, k int) Lista[Alumno] {
	list := CrearListaEnlazada[Alumno]()
	heapMin := h.CrearHeap(func(a, b *Alumno) int {
		return int(mean(b.Grades) - mean(a.Grades))
	})
	for _, alumno := range alumnos {
		if heapMin.Cantidad() < k {
			heapMin.Encolar(&alumno)
		} else if minAverage := mean(heapMin.VerMax().Grades); minAverage < mean(alumno.Grades) {
			heapMin.Desencolar()
			heapMin.Encolar(&alumno)
		}
	}
	for !heapMin.EstaVacia() {
		list.InsertarUltimo(*heapMin.Desencolar())
	}
	return list
}

// o(n log k)
