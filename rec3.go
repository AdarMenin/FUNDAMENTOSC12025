package assigns

import (
	queue "tdas/cola"
	he "tdas/heap"
)

// 1. Implementar una primitiva Filter(f func(T) bool) para el Heap, que deje al heap únicamente con los elementos para los que la función devuelva true. La primitiva debe funcionar en O(n), siendo n la cantidad de elementos inicialmente en el heap. Por supuesto, luego de aplicar la operación, el heap debe quedar en un estado válido para poder seguir operando. Justificar la complejidad de la primitiva implementada.

// plan: filtrar elementos agregandolos en un array diferente. Heapify -> o(2 * n) -> o(n)
func (h *heap[V]) Filter(f func(V) bool) {
	newArr := make([]V, 0)
	for _, val := range h.arr {
		if f(val) {
			newArr = append(newArr, val)
		}
	}
	h.arr = heapify(newArr, h.cmp)
}

// downheap desde n/2 (primer no hoja) hasta raíz
func heapify[V any](arr []V, cmp func(a, b V) int) []V {
	newArr := make([]V, len(arr))
	copy(newArr, arr)
	for i := len(arr) / 2; i >= 0; i-- {
		downHeap(i, len(newArr), newArr, cmp)
	}
	return newArr
}

func downHeap[V any](index, length int, arr []V, cmp func(V, V) int) {
	n := length
	for {
		left := index*2 + 1
		if left >= n {
			return
		}
		larger := left
		if right := left + 1; right < n && cmp(arr[left], arr[right]) < 0 {
			larger = right
		}

		if cmp(arr[index], arr[larger]) >= 0 {
			return
		}
		arr[index], arr[larger] = arr[larger], arr[index]
		index = larger
	}
}

// 2. Implementar una función eliminarRepetidos(arreglo []int) []int que dado un arreglo de números, nos devuelva otro en el que estén los elementos del original sin repetidos. La primera aparición debe mantenerse, y las demás no ser consideradas. Indicar y justificar la complejidad del algoritmo implementado.

func EliminarRepetidos(arr []int) []int {
	res := make([]int, 0)
	appended := map[int]bool{}
	for _, v := range arr {
		if _, ex := appended[v]; !ex {
			res = append(res, v)
			appended[v] = true
		}
	}
	return res
}

// 3. Se tiene un árbol binario que representa la fase eliminatoria del mundial. En cada nodo guarda el nombre del país, así como la cantidad de goles que convirtió en dicha fase (incluyendo la tanda de penales, si fuera necesario). El padre del nodo debe si o si tener al hijo que ganó (tuvo mayor cantidad de goles). Implementar una primitiva para el árbol donde solamente están los nombres de los equipos en las hojas (no en los internos), y deje el árbol completado con los ganadores en cada fase. Se puede asumir que el árbol es o bien completo, o que al menos todos los nodos internos tienen exactamente 2 hijos. La cantidad de goles en la raíz no es relevante. La estructura del árbol es:
type tree struct {
	pais  string
	goles int
	izq   *tree
	der   *tree
}

func (t *tree) completarGanadores() {
	if t == nil || t.izq == nil || t.der == nil {
		return
	}
	t.izq.completarGanadores()
	t.der.completarGanadores()
	if t.izq.goles > t.der.goles {
		t.pais = t.izq.pais
	} else {
		t.pais = t.der.pais
	}
}

// Explicar detalladamente cómo modificarías la implementación del ABB para poder tener una primitiva Maximo y Minimo que nos devuelva las claves máximas y mínimas, y que se realice en tiempo constante.
// puntero al mínimo y máximo (más a la derecha y más a la izquierda). Si se guarda un elemento simplemente se verifica que su clave sea menor a al nodo guardado cómo máximo, y al revés para el mínimo. En cualquier caso se actualiza la referencia. En el caso de borrar, se hará adaptará la búsqueda para tener acceso al padre del nodo, para en caso de borrar el nodo "máximo o mínimo" simplemente reemplazar la referencia por su padre. Las operaciones de ver máximo y mínimo serán de tiempo constante dado que solo se desreferencia el puntero y se devuelve la clave. Asimismo, al tener que actualizarlas, sea en guardar o borrar, su complejidad estará comprendida en las propias operaciones mencionadas (o (log n))

// Implementar una primitiva para el hash cerrado filtro(func(V) bool) que elimine del hash todas las claves del mismo que tengan asociado un valor para el cuál la función devuelva false. Indicar y justificar la complejidad de la primitiva implementada. Ejemplo: si mi diccionario es de cadenas a números como el de arriba, e invocamos a la primitiva con una función que devuelve true para los números pares y false para los impares, el diccionario debe quedar como el de abajo:

func (h *hashCerrado[K, V]) filtrar(f func(V) bool) {
	for _, el := range h.table {
		if !f(el.value) {
			el.state = DELETED
			h.occupied--
			h.erased++
		}
	}
	// if float64(h.occupied + h.erased) / float64(h.capacity) >= 0.65 && h.capacity > 11 {
	// 	redimension()
	// }
}

// o(n) -> iterar todos las celdas de la tabla (arreglo)

// Implementar un algoritmo que dado un arreglo de números, determine si hay un elemento dentro del mismo que aparece al menos la mitad veces. La complejidad del algoritmo debe ser lineal. Justificar la complejidad del algoritmo implementado.
func MoreThanHalf(arr []int) bool {
	appearances := map[int]int{}
	for _, v := range arr {
		if _, ex := appearances[v]; !ex {
			appearances[v] = 1
		} else {
			appearances[v]++
		}
	}
	for _, v := range appearances {
		if v >= len(arr)+1 {
			return true
		}
	}
	return false
}

// Implementar un algoritmo que reciba un arreglo de n números, y un número k, y devuelva los k números dentro del arreglo cuya suma sería la máxima (entre todos los posibles subconjuntos de k elementos de dicho arreglo). Indicar y justificar la complejidad de la función implementada.
func LaSumaMaxima(arr []int, k int) []int {
	if len(arr) == k {
		return arr
	}
	res := make([]int, 0, k)
	h := he.CrearHeap(func(a, b int) int { return b - a })
	for _, v := range arr {
		if h.Cantidad() < k {
			h.Encolar(v)
		} else if h.VerMax() < v {
			h.Desencolar()
			h.Encolar(v)
		}
	}
	for !h.EstaVacia() {
		res = append(res, h.Desencolar())
	}
	return res
}

// o (n * log k). Se itera todo el arreglo y en el peor de los casos se deberá encolar / desencolar todos los elementos, asumiendo que los k números sean los k últimos del arreglo original

// Implementar la primitiva Invertir() para el Heap, que invierta su forma de comparar los elementos (es decir, si era de máximos, ahora sea de mínimos), sin modificar las funciones y primitivas previamente implementadas (simplemente contener todo el cambio dentro de la primitiva). Indicar y justificar la complejidad del algoritmo. Indicar qué consecuencias podría tener esta forma de implementación si se invoca a la primitiva Invertir una cantidad k de veces, y cómo podría resolverse si se permitiera modificar otras funciones y/o primitivas (y/o la estructura del heap en sí).
// si se pudiera modificar la estructura, solo se debería invertir la función de comparación y llamar a heapify nuevamente.

func (h *heap[V]) Invertir() {
	f := h.cmp
	h.cmp = func(a, b V) int { return -f(a, b) }
	h.arr = heapify(h.arr, h.cmp)
}

// o(n) -> o(n * k)
// si se puedira modificar la estructura, no cambiaría demasiado dado que de igual manera se deberá llamar a heapify para "reconstruir" el arreglo de forma que sea apto para el nuevo método de comparación. Sin embargo, en el contexto del 'nesting' de funciones, agregar una primitiva para comparación con un flag de 'inverted' mantendría el o(1)

// Implementar la primitiva Interseccion(otro *abb[K, V]) Lista[K] para el ABB que nos devuelva una lista ordenada con la intersección entre el árbol y el recibido por parámetro, que estén ocupando el mismo lugar en el árbol. Indicar y justificar la complejidad del algoritmo implementado. En el ejemplo a continuación, la intersección sería [4, 10, 18, 20].
func (bst *abb[K, V]) Interseccion(other *abb[K, V]) Lista[K] {
	list := CrearListaEnlazada[K]()
	if bst == nil || other == nil || bst.elements == 0 || other.elements == 0 {
		return list
	}
	bst.root.interseccion(other.root, list, bst.functionCmp)
	return list
}

// o (t + k), t cantidad de nodos en BST 1 y, k en BST 2.

func (root *nodoABB[K, V]) interseccion(otherRoot *nodoABB[K, V], l Lista[K], cmp func(a, b K) int) {
	if root == nil || otherRoot == nil {
		return
	}
	root.left.interseccion(otherRoot.left, l, cmp)
	if cmp(root.key, otherRoot.key) == 0 {
		l.InsertarUltimo(root.key)
	}
	root.right.interseccion(otherRoot.right, l, cmp)
}

/* Responder las siguientes preguntas sobre árboles, detalladamente.
a. Suponer que implementamos una primitiva que invierte todo hijo derecho con el hijo izquierdo, similar a lo practicado en clase, pero se realiza sobre un ABB. ¿Podemos decir que ahora el ABB se comporta con la propiedad de ABB invertida?
Si, asumiendo que se invierta también la función de comparación. En caso contrario no, en el primer Guardado se romperá la relación "invertida".

b. Suponer que queremos hacer un ejercicio típico de árboles, de los sencillos, como calcular la cantidad de hojas de un árbol. En general, lo implementaríamos de forma recursiva, por ejemplo, con un preorder. ¿Cómo lo harías, siguiendo la misma lógica de recorrido, para realizarlo de forma iterativa? ¿Utilizarías alguna otra estructura de datos vista en la materia? ¿cómo quedaría la complejidad?
o(n). Con una pila.
c. Si un árbol cumple propiedad de ABB, podemos recorrer los elementos en orden en tiempo lineal. Si un árbol cumple la propiedad de heap (de mínimos), ¿se puede hacer lo mismos?
No, el ABB te asegura que todos los elementos a la izquierda son menores y la derecha mayores, en cambio, el heap sólo impone que el nodo sea más grande o igual a sus hijos, por ende, no existe una manera de recorrerlo linealmente que garantice que los elementos van a mantener el orden correcto. Por lo mencionado, la única opción de obtener los elementos en orden sería usar una lista e ir desencolando los mayores (max-heap) e insertarlos primeros, lo que costaría o(n log n)
*/

// 4. Tenemos un arreglo de n elementos en el que cada elemento se encuentra a lo sumo k posiciones de la que le correspondería si el arreglo estuviera ordenado (2 ≤ k ≤ n). Implementar un algoritmo de ordenamiento que funcione en O(n log k).
func ordenarKDesordenado(arr []int, k int) {
	// Crear un heap mínimo
	if k == 0 {
		return
	}
	heap := he.CrearHeapArr(arr[:k+1], func(a, b int) int { return CmpInts(b, a) }) // O(k)
	index := 0

	for i := k + 1; i < len(arr); i++ {
		arr[index] = heap.Desencolar() // O(log k)
		index++
		heap.Encolar(arr[i]) // O(log k)
	}

	// Extraer los elementos restantes
	for !heap.EstaVacia() {
		arr[index] = heap.Desencolar()
		index++
	}
}

// Diseñar un TDA Diccionario en el que guardar, obtener, borrar y ver si pertenece sea O(1). Adicionalmente, que al iterarlo se pueda recorrer las claves en el orden en el que fueron guardadas (en caso de guardarse para actualizar el dato nada más, tener en cuenta la primera realización). Explicar cómo sería la estructura del TDA, así como sus primitivas (especialmente las de guardar y borrar), y cómo funcionaría el iterador externo de las estructura para poder iterar en el orden mencionado. Considerar todos los TDAs implementados durante la cursada, justamente implementados.

// un hash cerrado normal pero combinado con una lista doblemente enlazada para poder borrar en o(1) simplemente conectando el nodo anterior.next con el nodo borrado.nex
// la celda del hash cerrado tendra como normalmente, ESTADO, CLAVE, VALOR y se agrega un puntero al nodo que le corresponda. entonces a la hora de guardar, se lo hace normalmente, resolviendo las colisiones de manera lineal. Una vez se encuentra una celda vacía, se establecen los valores de CLAVE, VALOR Y ESTADO Y el puntero al nodo creado que se inserta al final de la lista enlazada. Para borrar, se cambia el ESTADO a borrado y se reconectan los nodos como ya mencionado. Para iterar internamente sólo se recorrerá la lista enlazada con normalidad (cada nodo de la lista enlazada tiene un puntero a la celda que le corresponda, next y prev). El iterador externo será un estructura con un único puntero al nodo actual. Para .Siguiente() simplemente se hará iter.cur = iter.cur.next. Y para VerActual(): return iter.cur.celda.key, iter.cur.celda.valor
type cellHash[K, V any] struct {
	key      K
	value    V
	occupied bool
	node     *nodoList[K, V]
}

type nodoList[K, V any] struct {
	cell       *cellHash[K, V]
	prev, next *nodoList[K, V]
}

type doubleLinked[K, V any] struct {
	first, last *nodoList[K, V]
}

type dic[K, V any] struct {
	table    []*cellHash[K, V]
	cmp      func(a, b K) bool
	list     *doubleLinked[K, V]
	cantidad int
}

// Tenemos un arreglo de números de 1 a n, ordenado. A dicho arreglo se le quita un elemento. Implementar un algoritmo que determine qué elemento falta en el arreglo. Indicar y justificar la complejidad del algoritmo implementado.
func elementoFaltante(arr []int) int {
	for i, v := range arr {
		if i+1 != v {
			return i + 1
		}
	}
	return -1
}

// Implementar en Go una primitiva que reciba un árbol binario que representa un heap (árbol binario izquierdista, que cumple la propiedad de heap), y devuelva la representación en arreglo del heap. La firma de la primitiva debe ser RepresentacionArreglo() []T. Indicar y justificar la complejidad de la primitiva. La estructura del árbol binario es:
type ab[T any] struct {
	left, right *ab[T]
	dato        T
}

func (bt *ab[T]) RepresentacionArreglo() []T {
	res := make([]T, 0)
	q := queue.CrearColaEnlazada[*ab[T]]()
	q.Encolar(bt)
	for !q.EstaVacia() {
		n := q.Desencolar()
		res = append(res, n.dato)
		if n.left != nil {
			q.Encolar(n.left)
		}
		if n.right != nil {
			q.Encolar(n.right)
		}
	}
	return res
}

// o(n) -> recorrer todos los nodos
// La primitiva realiza un recorrido en amplitud (BFS: Breadth-first search) del árbol binario, encolando los hijos izquierdo y derecho de cada nodo. Este recorrido garantiza que los elementos se visiten en el mismo orden que tendrían en la representación en arreglo de un heap. Cada nodo se procesa una única vez, por lo que la complejidad temporal es O(n), siendo n la cantidad de nodos del árbol. La complejidad espacial también es O(n), por el arreglo resultante y la cola auxiliar.

func (bt *ab[T]) RepresentacionArreglo2() []T {
	res := make([]T, 0)
	llenar(bt, res, 0)
	return res
}

func llenar[T any](n *ab[T], arr []T, i int) {
	if n == nil || i >= len(arr) {
		return
	}
	arr[i] = n.dato
	llenar(n.left, arr, 2*i+1)
	llenar(n.right, arr, 2*i+2)
}

// Implementar una función que reciba un arreglo de números y determine cuáles aparecen una única vez. Indicar y justificar la complejidad del algoritmo implementado.

func NoRepetidos(arr []int) []int {
	NoRepetidos := map[int]bool{}
	res := make([]int, 0)
	for _, v := range arr {
		if _, ex := NoRepetidos[v]; ex {
			NoRepetidos[v] = false
		} else {
			NoRepetidos[v] = true
		}
	}
	for k, v := range NoRepetidos {
		if v {
			res = append(res, k)
		}
	}
	return res
}

// Implementar una primitiva para el árbol binario EsABB(func(T, T) int) bool que reciba una función de comparación y determine si el árbol cumple con la propiedad de ABB para dicha función de comparación. Indicar y justificar la complejidad del algoritmo implementado.
func (ar *abb[K, V]) EsABB(cmp func(K, K) int) bool {
	return esABBRec(ar.root, nil, nil, cmp)
}

func esABBRec[K, V any](n *nodoABB[K, V], min, max *K, cmp func(K, K) int) bool {
	if n == nil {
		return true
	}
	if (min != nil && cmp(n.key, *min) <= 0) || (max != nil && cmp(n.key, *max) >= 0) {
		return false
	}
	return esABBRec(n.left, min, &n.key, cmp) && esABBRec(n.right, &n.key, max, cmp)
}

// Implementar en Go una primitiva para un árbol binario izquierdista, que reciba la cantidad de nodos que tiene, y devuelva el dato del elemento más a abajo y a la derecha del árbol. En los árboles de las figuras mostradas, se debe devolver en ambos casos 4. Para que el ejercicio se pueda considerar como aprobable, debe resolverse en no más que O(n), sin contar con otros errores. Para que se considere completamente bien, debe ejecutar en O(log n). Justificar la complejidad del algoritmo implementado. A fines del ejercicio, considerar que la estructura del árbol binario es:

func (n *nodoABB[K, V]) MasAbajoYDerecha(cantidadNodos int) V {
	if n == nil {
		panic("")
	}
	if cantidadNodos == 1 && n != nil {
		return n.value
	}
	path := make([]int, 0)
	for cantidadNodos > 1 {
		path = append(path, cantidadNodos%2)
		cantidadNodos /= 2
	}

	curr := n
	for i := len(path) - 2; i >= 0; i-- {
		if path[i] == 0 {
			curr = curr.left
		} else {
			curr = curr.right
		}
	}
	return curr.value
}

// mas abajo -> leaf
// más derecha -> ?

// si el índice es inpar -> hijo izquierdo, sino derecho (i*2 + 2) -> (i+1)*2 siempre es par
func CalcularCaminoAlUltimo(n int) []int {
	path := []int{}
	for cur := n - 1; cur != 0; {
		cur = (cur - 1) / 2
		path = append(path, cur)
	}
	return path
}
