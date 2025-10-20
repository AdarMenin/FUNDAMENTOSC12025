package assigns

import (
	h "tdas/heap"
	s "tdas/pila"
)

// Ejercicio 1.a: Implementar una primitiva para el ABB, que devuelva una lista con las claves del mismo, ordenadas tal que si insertáramos las claves en un ABB vacío, dicho ABB tendría la misma estructura que el árbol original.
func (bst *abb[K, V]) Claves2() []K {
	s := s.CrearPilaDinamica[*nodoABB[K, V]]()
	res := []K{}
	if bst == nil || bst.root == nil {
		return res
	}
	s.Apilar(bst.root)
	for !s.EstaVacia() {
		n := s.Desapilar()
		res = append(res, n.key)
		if n.right != nil {
			s.Apilar(n.right)
		}
		if n.left != nil {
			s.Apilar(n.left)
		}
	}
	return res
}

// 1.b: lo mismo que antes pero solo las claves del subárbol con raíz de clave X
func (bst *abb[K, V]) ClavesSubArbol(key string) []string {
	st := s.CrearPilaDinamica[*nodoABB[K, V]]()
	res := []string{}
	if bst == nil || bst.root == nil {
		return res
	}
	foundKey := false
	st.Apilar(bst.root)
	for !st.EstaVacia() {
		n := st.Desapilar()
		if !foundKey && n.name == key {
			st = s.CrearPilaDinamica[*nodoABB[K, V]]()
			st.Apilar(n)
			foundKey = true
			continue
		}
		if foundKey {
			res = append(res, n.name)
		}
		if n.right != nil {
			st.Apilar(n.right)
		}
		if n.left != nil {
			st.Apilar(n.left)
		}
	}
	return res
}

// 2. Implementar un algoritmo que reciba un arreglo desordenado de n enteros y un número K y determinar en O(n) si existe un par de elementos en el arreglo que sumen exactamente K.
func ParSumaK(arr []int, k int) bool {
	dict := map[int]bool{}
	for _, v := range arr {
		if _, exists := dict[k-v]; exists {
			return true
		}
		dict[v] = true
	}
	return false
}

// 3: Escribir en Go una función k-merge que reciba k arreglos ordenados de h elementos cada uno (en total tenemos n = k*h elementos) y devuelva uno nuevo con todos los n elementos ordenados.
// idea: encolar de cada arreglo un índice i (desde 0 a h-1) en un heap de minimos, desencolar agregar a arreglo y encolar el siguiente del arreglo que desencolamos

const H int = 5
const K int = 5

type item struct {
	arr          *[H]int
	valor, index int
}

func KMerge(matrix [K][H]int) [K * H]int {
	h := h.CrearHeap(func(a, b *item) int { return b.valor - a.valor })
	total := K * H
	for _, arr := range matrix {
		h.Encolar(&item{arr: &arr, index: 0, valor: arr[0]})
	}
	result := make([]int, 0, total)
	for !h.EstaVacia() {
		item := h.Desencolar()
		result = append(result, item.valor)
		item.index++
		if len(*item.arr)-1 >= item.index {
			item.valor = (*item.arr)[item.index]
			h.Encolar(item)
		}
	}
	return [K * H]int(result)
}

// 4. Dada una lista, hacer una función que devuelva una nueva lista con todos los elementos de la lista original que no estén repetidos, y en el mismo orden relativo a la lista original.

func IgnoreRepeated[V comparable](arr1, arr2 []V) []V {
	dict := map[V]bool{}
	res := []V{}
	for _, arr := range []*[]V{&arr1, &arr2} {
		for _, v := range *arr {
			if _, exists := dict[v]; exists {
				dict[v] = false
			} else {
				dict[v] = true
			}
		}
	}
	for _, arr := range []*[]V{&arr1, &arr2} {
		for _, v := range *arr {
			if dict[v] {
				res = append(res, v)
			}
		}
	}
	return res
}

// 5. Implementar una primitiva para el árbol binario (no ABB) que determine si el mismo cumple propiedad de AVL. La estructura del árbol es:
type arbol struct {
	izq  *arbol
	der  *arbol
	dato int
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (raiz *nodoABB[K, V]) isAVL() (int, bool) {
	if raiz == nil {
		return 0, true
	}

	altIzq, isAvlIzq := raiz.left.isAVL()
	altDer, isAvlDer := raiz.right.isAVL()
	return 1 + max(altIzq, altDer), isAvlIzq && isAvlDer && abs(altIzq-altDer) <= 1
}
func (bst *abb[K, V]) IsAVL() bool {
	if bst.root == nil {
		return true
	}
	_, isAVL := bst.root.isAVL()
	return isAVL
}

// 19/05/2025 parcial
// Implementar una primitiva para el ABB func (arbol *abb[K, V]) AncestroComun(clave1, clave2 K) K que reciba 2 claves y devuelva el último ancestro en común entre ambas claves. Dicho ancestro en común podría ser incluso alguna de estas claves. Si alguna clave pasada no se encuentra en el árbol, finalizar con panic. Indicar y justificar la complejidad de la primitiva implementada.

func (bst *abb[K, V]) findNode(ptrRoot **nodoABB[K, V], key K) **nodoABB[K, V] {
	for *ptrRoot != nil {
		if cmp := bst.functionCmp((*ptrRoot).key, key); cmp == 0 {
			return ptrRoot
		} else if cmp > 0 {
			ptrRoot = &(*ptrRoot).left
		} else {
			ptrRoot = &(*ptrRoot).right
		}
	}
	return ptrRoot
}

func (bst *abb[K, V]) AncestroComun(c1, c2 K) K {
	if bst == nil || bst.elements <= 1 {
		panic("Error: keys weren't present")
	}
	var nodeK1, nodeK2 *nodoABB[K, V]
	candidate := bst.root
	for candidate != nil {
		cmpK1 := bst.functionCmp(candidate.key, c1)
		cmpK2 := bst.functionCmp(candidate.key, c2)
		if cmpK1 == 0 {
			nodeK1 = candidate
		}
		if cmpK2 == 0 {
			nodeK2 = candidate
		}
		if cmpK1 > 0 && cmpK2 > 0 { // c1 / c2 <= cand.key
			candidate = candidate.left
		} else if cmpK1 < 0 && cmpK2 < 0 {
			candidate = candidate.right
		} else {
			break
		}
	}
	if nodeK1 == nil && *bst.findNode(&candidate, c1) == nil {
		panic("Clave 1 no encontrada")
	}
	if nodeK2 == nil && *bst.findNode(&candidate, c2) == nil {
		panic("Clave 2 no encontrada")
	}
	return candidate.key
}

// 2. Implementar una función func minimoExcluido(arr []int) int que dado un arreglo de valores enteros (mayores o iguales a 0), obtenga el mínimo valor que no se encuentre en el arreglo. Indicar y justificar la complejidad del algoritmo (explicar en detalle este paso, porque es fácil que se te puedan pasar detalles importantes a explicar).

func MinimoExcluido(arr []int) int {
	nums := map[int]struct{}{}
	for _, v := range arr {
		nums[v] = struct{}{}
	}
	for i := range len(arr) {
		if _, ex := nums[i]; !ex {
			return i
		}
	}
	return len(arr)
}

// 3. Realizar el seguimiento de las siguientes operaciones sobre un heap de máximos: a. Constuir el heap a partir del arreglo [5, 3, 6, 1, 4, 7, 8, 10] b. Sobre el heap resultante del punto (a): Encolar 7, Desencolar, Desencolar, Encolar 13, Desencolar.
// a) downheap desde n/2 a 0
// [5, 3, 6, 1, 4, 7, 8, 10] -> [5, 3, 6, 10, 4, 7, 8, 1] -> [5, 10, 6, 3, 4, 7, 8, 1]
// -> [10, 5, 6, 3, 4, 7, 8, 1]
// b) encolar 7: [10, 5, 6, 3, 4, 7, 8, 1, 7] -> [10, 5, 6, 7, 4, 7, 8, 1, 3] -> [10, 7, 6, 5, 4, 7, 8, 1, 3]
// desencolar 3x [3, 7, 6, 5, 4, 7, 8, 1, 10] -> [3, 7, 8, 5, 4, 7, 6, 1] -> [8, 7, 3, 5, 4, 7, 6, 1]
// [8, 7, 3, 5, 4, 7, 6, 1] -> [1, 7, 3, 5, 4, 7, 6] -> [1, 7, 7, 5, 4, 3, 6] -> [7, 1, 7, 5, 4, 3, 6]
// [7, 1, 7, 5, 4, 3, 6] -> [6, 1, 7, 5, 4, 3] -> [6, 3, 7, 5, 4, 1] -> [7, 3, 6, 5, 4, 1]
// encolar 13: [7, 3, 6, 5, 4, 1, 13] -> [7, 3, 13, 5, 4, 1, 6] -> [13, 3, 7, 5, 4, 1, 6]
// desencolar: [13, 3, 7, 5, 4, 1, 6] -> [6, 3, 7, 5, 4, 1] -> [6, 5, 7, 3, 4, 1] -> [7, 5, 6, 3, 4, 1]
