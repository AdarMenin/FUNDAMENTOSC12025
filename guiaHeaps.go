package assigns

import (
	h "tdas/cola_prioridad"
	l "tdas/lista"
)

// 1. Implementar en lenguaje Go una función recursiva con la firma func esHeap(arr []int). Esta función debe devolver true o false de acuerdo a si el arreglo que recibe como parámetro cumple la propiedad de heap (de mínimos).

type heap[V any] struct {
	arr      []V
	cmp      func(a, b V) int
	cantidad int
}

func EsHeap(arr []int) bool {
	if len(arr) <= 1 {
		return true
	}
	return esHeap(0, arr)
}
func esHeap(i int, arr []int) bool {
	lChild := i*2 + 1
	if (lChild < len(arr) && !(arr[i] <= arr[lChild])) || (lChild+1 < len(arr) && !(arr[i] <= arr[lChild+1])) {
		return false
	}
	return true && esHeap(lChild, arr) && esHeap(lChild+1, arr)
}

// 2. Implementar una primitiva para el heap (de máximos) que obtenga los 3 elementos más grandes del heap en O(1).
func (h *heap[V]) ObtenerTresMaximos() []V {
	if h.cantidad <= 3 {
		return h.arr[:h.cantidad]
	}
	max := make([]V, 0, 3)
	max = append(max, h.arr[0])
	lChild := h.arr[1]
	rChild := h.arr[2]
	lGrandSon := h.maxHijo(1)
	rGrandSon := h.maxHijo(2)
	if lGrandSon != 1 && h.cmp(rChild, h.arr[lGrandSon]) < 0 {
		max = append(max, []V{lChild, h.arr[lGrandSon]}...)
	} else if rGrandSon != 1 && h.cmp(lChild, h.arr[rGrandSon]) < 0 {
		max = append(max, []V{rChild, h.arr[rGrandSon]}...)
	} else {
		max = append(max, []V{lChild, rChild}...)
	}
	return max
}

func (h *heap[V]) maxHijo(i int) int {
	lChild := i*2 + 1
	if lChild >= len(h.arr) {
		return -1
	}
	if lChild+1 < len(h.arr) && h.cmp(h.arr[lChild], h.arr[lChild+1]) < 0 {
		return lChild + 1
	}
	return lChild
}

// 3. Si en el ejercicio anterior en vez de quererse los 3 elementos más grandes, se quisieran los K elementos más grandes ¿cómo se debería proceder? ¿Cuál terminaría siendo la complejidad del algoritmo?
// crear un heap de máximos auxiliar. Guardo la raíz del heap existente en el heap auxiliar. desencolo un elemento del heap de máximos y agrego sus hijos. así hasta haber removido K elementos del heap auxiliar
// Complejidad de O (3 * k * log k), en el peor de los casos encolo 2k hijos y remuevo k del heap auxiliar

// 4. En un heap de máximos ¿cuáles son las posibles posiciones del arreglo donde podría encontrarse el mínimo?
// basandose en una representación de árbol, en las hojas. Basándose en las posiciones del arreglo serían los últimos 2^k, siendo k los niveles o desde n / 2 hasta n-1.

// 5. Realizar el seguimiento del algoritmo heapsort para ordenar el siguiente arreglo: [ 4, 7, 8, 14, 10, 9, 16, 2, 3, 1 ].
// heapify (downheap del último nodo no hoja n/2 al primero) para heap-max y "pretendo" desencolar (intercambiar último con raíz, "reducir" la longitud y downheap del ahora primero)
// [ 0, 1, 2, 3, 4, 5,   6,  7, 8, 9 ] -> [ 0, 1, 2, 3, 4, 5,   6,  7, 8, 9 ]
// [ 4, 7, 8, 14, 10, 9, 16, 2, 3, 1 ] -> [ 4, 7, 16, 14, 10, 9, 8, 2, 3, 1 ]

// [ 0, 1, 2, 3, 4, 5,   6,  7, 8, 9 ]
// [ 16, 14, 4, 7, 10, 9, 8, 2, 3, 1 ]

// "desencolo"
// [ 0, 1, 2, 3, 4, 5,   6,  7, 8, 9 ]
// [ 14, 10, 4, 7, 1, 9, 8, 2, 3, 16 ]
// [16]

// 6. ¿Puede utilizarse un Heap para implementar el TDA cola (en el que se extraen los elementos en el orden en que fueron insertados)? ¿Y para implementar el TDA pila?
// Si. Cada elemento que ingreso se le asigna una prioridad menor al elemento 'anterior'. Esto puede llevarse a cabo con un struct que tenga un campo int y se lleve un contador que va decreciendo. El mayor sería el primero en haber sido encolado. Para la pila se puede hacer algo semejante donde el campo int sería la cantidad de elementos en la "pila", donde el mayor sería equivalente al tope. Obviamente no sería eficiente dado que las primitivas serían O(log n) excepto verTope o semejante.

// 7. Hacer el seguimiento de las siguientes operaciones sobre un heap (de mínimos), mostrando el estado de la estructura después de cada modificación:

// Crear un heap de mínimos desde el arreglo [8, 2, 1, 5, 10, 6, 14, 4].
// heapify: downheaps donde se intercambia Nodo X por el hijo Min(Y, W) si X es mayor a ellos (para subir los mínimos)
/*
[0, 1, 2, 3, 4,  5,  6,  7]
[8, 2, 1, 5, 10, 6, 14, 4]
[8, 2, 1, 4, 10, 6, 14, 5]
[1, 2, 8, 4, 10, 6, 14, 5]

Sobre el heap resultante del punto anterior, realizar las siguientes operaciones: encolar(6), encolar(3), encolar(17), desencolar(), encolar(7), desencolar().
[1, 2, 8, 4, 10, 6, 14, 5]
encolar(6) [1, 2, 8, 4, 10, 6, 14, 5, 6] -> downheap sin cambios
encolar(3) [1, 2, 8, 4, 10, 6, 14, 5, 6, 3] -> [1, 2, 8, 4, 3, 6, 14, 5, 6, 10]
...
*/

// 8. Escribir una función en Go que, dado un arreglo de n cadenas y un entero positivo k, devuelva una lista con las k cadenas más largas. Se espera que el orden del algoritmo sea O ( n + k log ⁡ n ). Justificar el orden.
func kCadenasMasLargas(arr []string, k int) l.Lista[string] {
	var lista l.Lista[string]
	heap := h.CrearHeapArr(arr, CmpStrings)
	for i := 0; i < k; i++ {
		lista.InsertarUltimo(heap.Desencolar())
	}
	return lista
}

// o(n) -> heapify: downheap del último nodo no hoja al primer elemento del arreglo (sumatoria de n/2^k que asumiendo k tiende a infinito, el heap más grande -> n)
// desencolar las k cadenas más grande del heap con cantidad n -> k * log n

// 9. Para implementar un TDA Cola de prioridad, nos proponen la siguiente solución: usar un arreglo desordenado (arr) para insertar los datos, y una variable (maximo) para poder obtener el máximo en O(1). Se mantiene actualizada la variable maximo cada vez que se encola o desencola. ¿Es una buena solución en el caso general? Justificar (recomendación: comparar contra la implementación de colas de prioridad vista en clase).
// o(1)  verMax, o(1) encolar, o(n) desencolar
// heap -> o(1)  verMax, o(log n) encolar, o(log n) desencolar
// encolar y desencolar -> o(1) + o(n) -> o(n) VS o(2logn). Logaritmico es sumamente superior

// 10. Se tienen k k arreglos de enteros previamente ordenados y se quiere obtener un arreglo ordenado que contenga a todos los elementos de los k k arreglos. Sabiendo que cada arreglo tiene tamaño h h, definimos como n n a la sumatoria de la cantidad de elementos de todos los arreglos, es decir, n = k × h n=k×h. Escribir en Go una función func KMerge(arr [][]int) que reciba los k k arreglos y devuelva uno nuevo con los n n elementos ordenados entre sí. La función debe ser de orden O ( n log ⁡ k ) O(nlogk). Justificar el orden del algoritmo propuesto.
type aux struct {
	arr *[]int
	i   int
}

func KMerge2(arr [][]int) []int {
	res := make([]int, 0)
	heap := h.CrearHeap(func(a, b *aux) int {
		return (*a.arr)[a.i] - (*b.arr)[b.i]
	})
	for _, arr := range arr {
		heap.Encolar(&aux{arr: &arr, i: 0})
	}
	for !heap.EstaVacia() {
		aux := heap.Desencolar()
		res = append(res, (*aux.arr)[aux.i])
		aux.i++
		if aux.i < len(*aux.arr) {
			heap.Encolar(aux)
		}
	}
	return res
}

// 11. Diseñar el TDA Mediana. Dicho TDA debe poder recibir un flujo de números y, en cualquier momento, debe poder consultársele cuál es la mediana de todos los elementos vistos hasta ese momento. La primitiva para agregar un nuevo número debe poder hacerse en O ( log ⁡ n ) O(logn) mientras que la operación de consultar la mediana debe ser O ( 1 ) O(1). Recordar que la mediana de una secuencia de números es el elemento que se encontraría a la mitad si la secuencia se encontrara ordenada (en caso de ser una cantidad par, se puede definir como el promedio entre ambos valores adyacentes del medio, o como uno de los dos de ellos de forma arbitraria).

// idea: un heap de máximos para la primera mitad y un heap de mínimos para la segunda mitad (minimo de la mitad más grande). Mediana: si impar, VerMax / verMin de alguno de los dos heaps. Se deberá balancear para que la cantidad entre ambos heaps no sea mayor a 1.

type Median interface {
	Guardar(int)
	Mediana() int
}

type median struct {
	primeraMitad, segundaMitad h.ColaPrioridad[int]
	cantidad                   int
}

func (m *median) Guardar(v int) {
	if m.primeraMitad.EstaVacia() || v <= m.primeraMitad.VerMax() {
		m.primeraMitad.Encolar(v)
	} else {
		m.segundaMitad.Encolar(v)
	}
	dif := m.primeraMitad.Cantidad() - m.segundaMitad.Cantidad()
	firstHalfHasMore := dif > 1
	secondHalfHasMore := dif < -1
	if firstHalfHasMore {
		m.segundaMitad.Encolar(m.primeraMitad.Desencolar())
	} else if secondHalfHasMore {
		m.primeraMitad.Encolar(m.segundaMitad.Desencolar())
	}
	m.cantidad++
}
func (m *median) Mediana() int {
	if m.cantidad == 0 {
		panic("no hay elementos")
	}
	if m.cantidad%2 == 0 {
		return (m.primeraMitad.VerMax() + m.segundaMitad.VerMax()) / 2
	}
	if m.segundaMitad.Cantidad() > m.primeraMitad.Cantidad() {
		return m.segundaMitad.VerMax()
	}
	return m.primeraMitad.VerMax()
}

func CreateADTMedian(cmpMaximos func(a, b int) int) Median {
	cmpMinimos := func(a, b int) int {
		return -1 * cmpMaximos(a, b)
	}
	return &median{primeraMitad: h.CrearHeap(cmpMaximos), segundaMitad: h.CrearHeap(cmpMinimos)}
}

// 12. Implementar un algoritmo que reciba un arreglo de n números, y un número k, y devuelva los k números dentro del arreglo cuya suma sería la máxima (entre todos los posibles subconjuntos de k elementos de dicho arreglo). La solución debe ser mejor que O(nlogn) si k << n. Indicar y justificar la complejidad de la función implementada.

func SumaMaxima(arr []int, k int) []int {
	if k >= len(arr) {
		return arr
	}
	res := make([]int, 0, k)
	heapMin := h.CrearHeap(func(a, b int) int { return b - a })
	for _, v := range arr {
		if heapMin.Cantidad() < k {
			heapMin.Encolar(v)
		}
		if heapMin.VerMax() < v {
			heapMin.Desencolar()
			heapMin.Encolar(v)
		}
	}
	for !heapMin.EstaVacia() {
		res = append(res, heapMin.Desencolar())
	}
	return res
}

// se hacen n veces (por el iterar un arreglo de n elementos) la operación de encolar + desencolar en el peor de los casos: o(n * 2 * log k), siendo k la cantidad máxima de elementos en el heap. Eso sumado a luego desencolar los k elementos restantes en el heap: o(k * log k + k-1 * log (k-1)...). Asumiendo que K es un numero pequeño
// o(n * 2 * log K + k * log k + k-1 * log (k-1)...) -> o(n * log k) considerando crecimiento asimptótico del big-oh

// Dado un arreglo de enteros y un número K, se desea que todos los elementos del arreglo sean mayores a K. Aquellos números que sean menores o iguales a K deberían combinarse de la siguiente forma: buscar los dos números más chicos del vector, sacarlos y generar uno nuevo de la forma Nuevo número = número-más-chico + 2 x segundo-más-chico. Por ejemplo, si K = 10 y los números más chicos del arreglo son 3 y 4: 3 + 2 * 4 = 11. Los números combinados pueden volver a ser combinados con otros en caso de ser necesario (en el ejemplo no lo es), aplicando la misma lógica hasta que el número resultante sea mayor a K. Implementar una función que reciba un arreglo de enteros, su largo y un número K, y devuelva una lista con los elementos que quedarían luego de aplicar las modificaciones. El arreglo original debe quedar en el estado original. El orden de la lista no es importante. En caso de no poderse combinar todos los elementos para que todos los elementos sea mayores a K, devolver nil. Determinar y justificar la complejidad del algoritmo implementado.

func GreaterThanK(arr []int, k int) []int {
	res := make([]int, 0)
	heapMin := h.CrearHeap(func(a, b int) int { return b - a })
	for _, v := range arr {
		if v >= k {
			res = append(res, v)
		} else {
			heapMin.Encolar(v)
		}
	}
	for heapMin.Cantidad() > 1 {
		a, b := heapMin.Desencolar(), heapMin.Desencolar()
		n := a + b*2
		if n >= k {
			res = append(res, n)
		} else {
			heapMin.Encolar(n)
		}
	}
	if !heapMin.EstaVacia() {
		return nil
	}
	return res
}

// o(n * log n). En el peor de los casos debo iterar por todos los elementos, siendo todos menores a K, encolarlos (log n) e ir haciendo las combinaciones entre ellos para obtener el reesultado final.

// 14. En clase vimos que se puede implementar un heap con un árbol izquierdista, o su representación equivalente en arreglo. Esta última, siendo mucho más sencilla de implementar. ¿Por qué no implementamos también el Árbol Binario de Búsqueda con una representación en arreglo, en vez de implementarlo con, valga la redundancia, árboles?
// El árbol binario de búsqueda no garantiza que sea completo sino que el nodo izquierdo debe ser menor a su padre y el derecho mayor al mismo. Por ende, no podría representarse en un arreglo al no existir una manera fácil y práctica de representar los nodos vacíos, que deberían ser posiciones vacías en el arreglo, cosa que para desbalanceos sería sumamente ineficiente (entre cada nodo habría posiciones que crecen a medida que los niveles son mayores). En el caso de los árboles autobalanceados, sería más sencillo llevar a cabo esa implementación pero el costo de reacomodar frente a rotaciones sería más elevado.
