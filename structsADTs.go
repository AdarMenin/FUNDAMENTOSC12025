package assigns

import (
	"fmt"
	"hash/fnv"
	l "tdas/lista"
	s "tdas/pila"
)

type state int

const (
	EMPTY state = iota
	DELETED
	OCCUPIED
	ERR_FINISHED_ITERATOR string = "El iterador termino de iterar"
	KEY_ERROR             string = "La clave no pertenece al diccionario"
)

type hashElem[K, V any] struct {
	key   K
	value V
	state state
}

type hashCerrado[K, V comparable] struct {
	capacity, occupied, erased uint64
	table                      []hashElem[K, V]
	equal                      func(K, K) bool
}

type iteradorHashCerrado[K, V comparable] struct {
	hash      *hashCerrado[K, V]
	pairsSeen uint64
	index     int
}

type hashFieldA[K, V any] struct {
	value V
	key   K
}

type openHash[K, V any] struct {
	capacity, pairs uint64
	table           []l.Lista[hashFieldA[K, V]]
	equal           func(K, K) bool
}

type IteradorHashO[K, V any] struct {
	hash   *openHash[K, V]
	iter   l.IteradorLista[hashFieldA[K, V]]
	bucket uint64
}

func convertirABytes[K any](clave K) []byte {
	return fmt.Appendf(nil, "%v", clave)
}
func hashAny[K any](key K, modulus uint64) uint64 {
	hash := fnv.New64a() // big endian
	hash.Write(convertirABytes(key))
	return hash.Sum64() % modulus
}

type compareFunction[K any] func(key1, key2 K) int

type nodoABB[K, V any] struct {
	name        string
	left, right *nodoABB[K, V]
	key         K
	value       V
	valor       int
}

type abb[K, V any] struct {
	root        *nodoABB[K, V]
	functionCmp compareFunction[K]
	elements    uint64
}

func CmpStrings(a, b string) int {
	if a == b {
		return 0
	} else if a > b {
		return 1
	}
	return -1
}

func CmpInts(a, b int) int {
	if a == b {
		return 0
	} else if a > b {
		return 1
	}
	return -1
}

func (abb *abb[K, V]) ToArray() []string {
	res := make([]string, abb.elements)
	abb.root._toArray(&res)
	return res
}
func (n *nodoABB[K, V]) _toArray(res *[]string) {
	if n == nil {
		return
	}
	n.left._toArray(res)
	*res = append(*res, n.name)
	n.right._toArray(res)
}

type iteradorABB[K, V any] struct {
	abb      *abb[K, V]
	stack    s.Pila[*nodoABB[K, V]]
	min, max *K
}

func createGenericNode[K, V any](key K, value V) *nodoABB[K, V] {
	return &nodoABB[K, V]{key: key, value: value}
}

// buscarPredecesor encuentra y devuelve el in-order predecesor del nodo recibido iterando al abb en busca del mayor de los menores. Es decir, el más a la derecha del primer hijo izquierdo del nodo recibido. Si el hijo izquierdo de la raíz no tuviese hijos derechos, él mismo sería el más grande de los menores.
// Como precondición se asume que el nodo raiz tiene un hijo izquierdo.
func buscarPredecesor[K, V any](pointerToRoot **nodoABB[K, V]) **nodoABB[K, V] {
	if *pointerToRoot == nil {
		return nil
	}
	predPtr := &(*pointerToRoot).left
	for (*predPtr).right != nil {
		predPtr = &(*predPtr).right
	}
	return predPtr
}

// buscarClave itera el ABB asumiendo que el doble puntero recibido como argumento apunta a la raíz. La función busca una clave (key) en el árbol y devuelve:
// Un doble puntero a un nodo existente si la clave se encuentra
// Un doble puntero a nil que indica la posición donde el nodo debería insertarse
// Aparte, un booleano, siendo true si la clave se encontro
func buscarClave[K, V any](key K, pointerToNode **nodoABB[K, V], fCmp compareFunction[K]) (**nodoABB[K, V], bool) {
	for *pointerToNode != nil {
		cmp := fCmp(key, (*pointerToNode).key)
		if cmp == 0 {
			return pointerToNode, true
		} else if cmp > 0 {
			pointerToNode = &(*pointerToNode).right
		} else { // cmp < 0: key < CURRENT_NODE_KEY
			pointerToNode = &(*pointerToNode).left
		}
	}
	return pointerToNode, false
}

func (abb *abb[K, V]) Cantidad() int {
	return int(abb.elements)
}

func (abb *abb[K, V]) Guardar(clave K, dato V) {
	pToNode, keyFound := buscarClave(clave, &abb.root, abb.functionCmp)
	if keyFound {
		(*pToNode).value = dato
		return
	}
	(*pToNode) = createGenericNode(clave, dato)
	abb.elements++
}

func (abb *abb[K, V]) Obtener(clave K) V {
	pToNode, keyFound := buscarClave(clave, &abb.root, abb.functionCmp)
	if !keyFound {
		panic(KEY_ERROR)
	}
	return (*pToNode).value
}

func (abb *abb[K, V]) Pertenece(clave K) bool {
	_, keyFound := buscarClave(clave, &abb.root, abb.functionCmp)
	return keyFound
}

func (abb *abb[K, V]) Borrar(clave K) V {
	pToNode, keyFound := buscarClave(clave, &abb.root, abb.functionCmp)
	if !keyFound {
		panic(KEY_ERROR)
	}
	val := (*pToNode).value
	hasLeftChild := (*pToNode).left != nil
	hasRightChild := (*pToNode).right != nil
	if !hasLeftChild && !hasRightChild { // no children
		(*pToNode) = nil
	} else if hasLeftChild && !hasRightChild { // left child
		nodeToErase := *pToNode
		(*pToNode) = (*pToNode).left
		nodeToErase.left = nil
	} else if !hasLeftChild && hasRightChild { // right child
		nodeToErase := *pToNode
		(*pToNode) = (*pToNode).right
		nodeToErase.right = nil
	} else { // 2 children -> look in-order predecessor
		pToReplacement := buscarPredecesor(pToNode)
		(*pToNode).key = (*pToReplacement).key
		(*pToNode).value = (*pToReplacement).value
		*pToReplacement = (*pToReplacement).left // predecessor may have left child or not
	}
	abb.elements--
	return val
}

func iterar[K, V any](node *nodoABB[K, V], desde, hasta *K, cmp compareFunction[K], visit func(clave K, dato V) bool) bool {
	if node == nil {
		return false
	}
	geqThanMin, leqThanMax := true, true
	if desde != nil {
		geqThanMin = cmp(node.key, *desde) >= 0 // node.key is greater or equal to range min
	}
	if hasta != nil {
		leqThanMax = cmp(node.key, *hasta) <= 0 // node.key is less or equal to range max
	}

	// don't go left if node < min
	if geqThanMin && node.left != nil {
		if !iterar(node.left, desde, hasta, cmp, visit) {
			return false
		}
	}
	if geqThanMin && leqThanMax && !visit(node.key, node.value) {
		return false
	}

	// don't go right if node > max
	if leqThanMax && node.right != nil {
		if !iterar(node.right, desde, hasta, cmp, visit) {
			return false
		}
	}
	return true
}

func (abb *abb[K, V]) Iterar(visit func(clave K, dato V) bool) {
	abb.IterarRango(nil, nil, visit)
}

func (abb *abb[K, V]) IterarRango(desde *K, hasta *K, visit func(clave K, dato V) bool) {
	if abb.elements == 0 {
		return
	}
	iterar(abb.root, desde, hasta, abb.functionCmp, visit)
}

func (i *iteradorABB[K, V]) HaySiguiente() bool {
	return !i.stack.EstaVacia()
}

// pushInOrderPathInRange pushea al stack del iterador aquellos elementos que estén dentro en la rama izquierda del nodo 'base' y dentro del rango [min, max]. En caso de que la clave del nodo sea menor al mínimo del rango, se descarta el sub-árbol izquierdo y se procede a mirar la rama izquierda del hijo derecho.
func pushInOrderPathInRange[K, V any](node *nodoABB[K, V], min, max *K, iter *iteradorABB[K, V]) {
	for cur := node; cur != nil; {
		if min != nil && iter.abb.functionCmp(cur.key, *min) < 0 {
			cur = cur.right // node < min -> avoid left subtree
			continue
		}
		if max != nil && iter.abb.functionCmp(cur.key, *max) > 0 {
			cur = cur.left // node > max -> avoid right subtree
			continue
		}
		iter.stack.Apilar(cur)
		cur = cur.left
	}
}

func (i *iteradorABB[K, V]) Siguiente() {
	if !i.HaySiguiente() {
		panic(ERR_FINISHED_ITERATOR)
	}
	erasedRight := i.stack.Desapilar().right
	if erasedRight != nil {
		pushInOrderPathInRange(erasedRight, i.min, i.max, i)
	}

}

func (i *iteradorABB[K, V]) VerActual() (K, V) {
	if !i.HaySiguiente() {
		panic(ERR_FINISHED_ITERATOR)
	}
	cur := i.stack.VerTope()
	return cur.key, cur.value
}

func (abb *abb[K, V]) Iterador() IterDiccionario[K, V] {
	return abb.IteradorRango(nil, nil)
}

func (abb *abb[K, V]) IteradorRango(desde, hasta *K) IterDiccionario[K, V] {
	st := s.CrearPilaDinamica[*nodoABB[K, V]]()
	iter := &iteradorABB[K, V]{abb: abb, stack: st, min: desde, max: hasta}
	if abb.root != nil {
		pushInOrderPathInRange(abb.root, desde, hasta, iter)
	}
	return iter
}

func CrearABB[K, V any](funcionCmp func(K, K) int) DiccionarioOrdenado[K, V] {
	return &abb[K, V]{functionCmp: funcionCmp}
}
func CrearABBStruct[K, V any](funcionCmp func(K, K) int) *abb[K, V] {
	return &abb[K, V]{functionCmp: funcionCmp}
}

type Diccionario[K, V any] interface {

	// Guardar guarda el par clave-dato en el Diccionario. Si la clave ya se encontraba, se actualiza el dato asociado
	Guardar(clave K, dato V)

	// Pertenece determina si una clave ya se encuentra en el diccionario, o no
	Pertenece(clave K) bool

	// Obtener devuelve el dato asociado a una clave. Si la clave no pertenece, debe entrar en pánico con mensaje
	// 'La clave no pertenece al diccionario'
	Obtener(clave K) V

	// Borrar borra del Diccionario la clave indicada, devolviendo el dato que se encontraba asociado. Si la clave no
	// pertenece al diccionario, debe entrar en pánico con un mensaje 'La clave no pertenece al diccionario'
	Borrar(clave K) V

	// Cantidad devuelve la cantidad de elementos dentro del diccionario
	Cantidad() int

	// Iterar itera internamente el diccionario, aplicando la función pasada por parámetro a todos los elementos del
	// mismo
	Iterar(func(clave K, dato V) bool)

	// Iterador devuelve un IterDiccionario para este Diccionario
	Iterador() IterDiccionario[K, V]
}
type DiccionarioOrdenado[K, V any] interface {
	Diccionario[K, V]

	AncestroComun(c1, c2 K) K

	// IterarRango itera sólo incluyendo a los elementos que se encuentren comprendidos en el rango indicado,
	// incluyéndolos en caso de encontrarse
	IterarRango(desde *K, hasta *K, visitar func(clave K, dato V) bool)

	// IteradorRango crea un IterDiccionario que sólo itere por las claves que se encuentren en el rango indicado
	IteradorRango(desde *K, hasta *K) IterDiccionario[K, V]
}
type IterDiccionario[K, V any] interface {

	// HaySiguiente devuelve si hay más datos para ver. Esto es, si en el lugar donde se encuentra parado
	// el iterador hay un elemento.
	HaySiguiente() bool

	// VerActual devuelve la clave y el dato del elemento actual en el que se encuentra posicionado el iterador.
	// Si no HaySiguiente, debe entrar en pánico con el mensaje 'El iterador termino de iterar'
	VerActual() (K, V)

	// Siguiente si HaySiguiente avanza al siguiente elemento en el diccionario. Si no HaySiguiente, entonces debe
	// entrar en pánico con mensaje 'El iterador termino de iterar'
	Siguiente()
}

type node[T any] struct {
	data T
	next *node[T]
}

type linkedList[T any] struct {
	length     int
	head, tail *node[T]
}

func createNode[T any](data T, next *node[T]) *node[T] {
	return &node[T]{data: data, next: next}
}

func CrearListaEnlazada[T any]() Lista[T] {
	return &linkedList[T]{
		head: nil, tail: nil, length: 0,
	}
}

func (l *linkedList[T]) EstaVacia() bool {
	return l.length == 0
}

func panicIfEmpty[T any](l *linkedList[T]) {
	if l.EstaVacia() {
		panic("asd")
	}
}
func (l *linkedList[T]) InsertarPrimero(data T) {
	node := createNode(data, l.head)
	if l.EstaVacia() {
		l.tail = node
	}
	l.head = node
	l.length++
}

func (l *linkedList[T]) InsertarUltimo(data T) {
	node := createNode(data, nil)
	if l.EstaVacia() {
		l.head = node
	} else {
		l.tail.next = node
	}
	l.tail = node
	l.length++
}

func (l *linkedList[T]) BorrarPrimero() T {
	panicIfEmpty(l)
	nodeToRemove := l.head

	if nodeToRemove.next == nil { // 1 element
		l.tail = nil
	}
	l.head = nodeToRemove.next
	l.length--
	return nodeToRemove.data
}
func (l *linkedList[T]) VerPrimero() T {
	panicIfEmpty(l)
	return l.head.data
}
func (l *linkedList[T]) VerUltimo() T {
	panicIfEmpty(l)
	return l.tail.data
}

func (l *linkedList[T]) Largo() int {
	return l.length
}

func (l *linkedList[T]) Iterador() IteradorLista[T] {
	return &IteratorL[T]{list: l, current: l.head, prev: nil}
}

func (l *linkedList[T]) Iterar(visitar func(T) bool) {
	curr := l.head
	for curr != nil {
		if !visitar(curr.data) {
			return
		}
		curr = curr.next
	}
}

type Lista[T any] interface {

	// EstaVacia devuelve verdadero si la lista tiene 0 elementos, false en caso contrario.
	EstaVacia() bool

	// InsertarPrimero inserta un elemento al principio de la lista.
	InsertarPrimero(T)

	// InsertarUltimo inserta un elemento al final de la lista.
	InsertarUltimo(T)

	// BorrarPrimero borra el primer elemento de la lista y devuelve su valor. Si está vacía entra en pánico.
	BorrarPrimero() T

	// VerPrimero devuelve el valor del primer elemento de la lista. Si está vacía entra en pánico.
	VerPrimero() T

	// VerUltimo devuelve el valor del último elemento de la lista. Si está vacía entra en pánico.
	VerUltimo() T

	// Largo devuelve la cantidad de elementos en la lista.
	Largo() int

	// Iterar itera la lista y aplica la función 'visitar' a cada elemento, en orden.
	// Deja de iterar cuando se termina la lista o si la función devuelve falso.
	Iterar(visitar func(T) bool)

	// Iterador devuelve un iterador para manipular la lista de manera controlada.
	Iterador() IteradorLista[T]
}
type IteradorLista[T any] interface {

	// VerActual devuelve el valor del elemento apuntado por el iterador.
	// Si el iterador ya iteró todos los elementos entra en pánico.
	VerActual() T

	// HaySiguiente devuelve verdadero si hay otro elemento para iterar en la lista.
	// Si el iterador ya iteró todos los elementos o si la lista está vacía entra en pánico.
	HaySiguiente() bool

	// Siguiente avanza el iterador al próximo elemento. Si el iterador ya iteró todos los elementos entra en pánico.
	Siguiente()

	// Insertar inserta un elemento en la posición actual del iterador. El iterador pasa a apuntar al elemento recién insertado.
	Insertar(T)

	// Borrar borra el elemento en la posición actual del iterador y devuelve su valor.
	// El iterador pasa a apuntar al elemento siguiente. Si el iterador ya iteró todos los elementos entra en pánico.
	Borrar() T
}

type IteratorL[T any] struct {
	list          *linkedList[T]
	current, prev *node[T]
}

func (iter *IteratorL[T]) HaySiguiente() bool {
	return iter.current != nil
}
func panicIfFinished[T any](iter *IteratorL[T]) {
	if !iter.HaySiguiente() {
		panic("asd")
	}
}

func (iter *IteratorL[T]) VerActual() T {
	panicIfFinished(iter)
	return iter.current.data
}

func (iter *IteratorL[T]) Siguiente() {
	panicIfFinished(iter)
	iter.prev = iter.current
	iter.current = iter.current.next
}

func (iter *IteratorL[T]) Insertar(data T) {
	node := createNode(data, iter.current)
	node.next = iter.current
	if iter.prev == nil { // ITERATOR -> HEAD or EMPTY LIST
		iter.list.head = node
	} else {
		iter.prev.next = node
	}

	iter.current = node

	if node.next == nil { // FINISHED ITERATOR (current pointed to NIL)
		iter.list.tail = node
	}

	iter.list.length++
}

func (iter *IteratorL[T]) Borrar() T {
	panicIfFinished(iter)
	nodeToRemove := iter.current
	iter.current = iter.current.next

	if iter.prev == nil { // HEAD
		iter.list.head = iter.current
	} else {
		iter.prev.next = iter.current
	}

	if iter.current == nil { // TAIL
		iter.list.tail = iter.prev
	}

	nodeToRemove.next = nil
	iter.list.length--
	return nodeToRemove.data
}
