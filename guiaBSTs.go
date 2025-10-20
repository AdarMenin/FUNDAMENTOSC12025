package assigns

import (
	q "tdas/cola"
	s "tdas/pila"
)

// Se tiene un árbol binario de búsqueda con cadenas como claves y función de comparación strcmp. Implementar una primitiva func (abb *abb) Mayores(cadena string) Lista[string] que, dados un ABB y una clave, devuelva una lista ordenada con las claves del árbol estrictamente mayores a la recibida por parámetro (que no necesariamente está en el árbol). Implementar sin utilizar el iterador Interno del ABB.

func (abb *abb[K, V]) Mayores(key K) []K {
	res := make([]K, 0)
	if abb != nil && abb.root != nil {
		_mayores(key, abb, abb.root, &res)
	}
	return res
}
func _mayores[K, V any](key K, tree *abb[K, V], root *nodoABB[K, V], list *[]K) {
	cmp := tree.functionCmp(root.key, key)
	if cmp > 0 { // root.key > key
		if root.left != nil {
			_mayores(key, tree, root.left, list)
		}
		*list = append(*list, root.key)
	}
	if root.right != nil {
		_mayores(key, tree, root.right, list)
	}
}

// 1 Dado un árbol binario, escribir una primitiva recursiva que determine la altura del mismo. Indicar y justificar el orden de la primitiva.
func (abb *abb[K, V]) Altura() int {
	return abb.root.relativeHeight()
}

func (n *nodoABB[K, V]) relativeHeight() int {
	if n == nil {
		return 0
	}
	lH := n.left.relativeHeight()
	rH := n.right.relativeHeight()
	if lH > rH {
		return 1 + lH
	}
	return 1 + rH
}

// o(n) -> necesitas recorrer todos los nodos para saber la altura exacta

// 2. Implementar una primitiva que devuelva la suma de todos los datos (números) de un árbol binario. Indicar y justificar el orden de la primitiva.
func (abb *abb[K, V]) Suma() int {
	return sumaRec(abb.root)
}

func sumaRec[K, V any](n *nodoABB[K, V]) int {
	if n == nil {
		return 0
	}
	return n.valor + sumaRec(n.left) + sumaRec(n.right)
}

// o(n) -> recorro todos los datos

// 4. Dado un árbol binario, escriba una primitiva recursiva que cuente la cantidad de nodos que tienen exactamente dos hijos directos. ¿Qué orden de complejidad tiene la función implementada?

func (abb *abb[K, V]) Cantidad2Hijos() int {
	if abb == nil {
		return 0
	}
	return abb.root._2hijos()
}

func (n *nodoABB[K, V]) _2hijos() int {
	if n == nil {
		return 0
	}
	dosHijos := 0
	if n.left != nil && n.right != nil {
		dosHijos = 1
	}
	return dosHijos + n.left._2hijos() + n.right._2hijos()
}

// o(n) debo recorrer todos los nodos para saber la cantidad

// 5. Escribir una primitiva con la firma func (arbol *Arbol) Invertir() que invierta el árbol binario pasado por parámetro, de manera tal que los hijos izquierdos de cada nodo se conviertan en hijos derechos.
func (abb *abb[K, V]) Invertir() {
	abb.root.invertir()
}
func (n *nodoABB[K, V]) invertir() {
	if n == nil {
		return
	}
	n.right, n.left = n.left, n.right
	n.left.invertir()
	n.right.invertir()
}

// o(n)

// Suponer que se tiene un ABB A con una función de comparación cmp1 con n n claves. También, se tiene otro ABB vacío B con función de comparación cmp2 (con cmp1 y cmp2 diferentes). ¿Es posible insertar en algún orden todas las claves de A en B de tal forma que ambos tengan exactamente la misma estructura? Si es posible, describir un algoritmo que permita lograr esto; si no lo es, razonar por qué. (Considerar que la lógica a emplear debe funcionar para cualquier valor de n n y cualquier estructura que tenga el ABB A.)

// si la función de comparación 2 es la inversa de la 1, se podrá reconstruir el árbol pero de manera simétrica, es decir, la rama derecha del A sería la izquierda del B. En cambio si las funciones de comparación son totalmente diferentes y no equivalentes, sin importar cómo se inserten los elementos, no existe una manera generalizada de reconstruir el árbol A, dado que con un solo cambio en la comparación de las claves, todo el orden relativo se perderá. Con cmp1 y cmp2 iguales, es posible si se tiene acceso al recorrido preorder o postorder del árbol A.

// 7. Se tiene un AVL con números enteros como claves (su función de comparación simplemente compara dichos valores de la forma tradicional). Su estado inicial puede reconstruirse a partir del preorder: 15 - 6 - 4 - 7 - 50 - 23. Hacer el seguimiento de las siguientes inserciones, incluyendo rotaciones intermedias: 71 - 27 - 38 - 19 - 11 - 21 - 24 - 25.
/* preorder: m l r

https://www.cs.usfca.edu/~galles/visualization/AVLtree.html

*/

// 9. Definimos como quiebre en un árbol binario cuando ocurre que: A- un hijo derecho tiene un solo hijo, y es el izquierdo B- un hijo izquierdo tiene un solo hijo, y es el derecho.
// Implementar una primitiva para el árbol binario func (arbol Arbol) Quiebres() int que, dado un árbol binario, nos devuelva la cantidad de quiebres que tiene. La primitiva no debe modificar el árbol. La estructura del tipo Arbol es:
func (abb *abb[K, V]) Quiebres() int {
	if abb == nil {
		return 0
	}
	return abb.root.quiebres()
}

func (n *nodoABB[K, V]) quiebres() int {
	if n == nil {
		return 0
	}
	count := 0
	if l := n.left; l != nil && l.left == nil && l.right != nil {
		count++
	}
	if r := n.right; r != nil && r.right == nil && r.left != nil {
		count++
	}
	return count + n.left.quiebres() + n.right.quiebres()
}

func (abb *abb[K, V]) Quiebres2() int {
	if abb == nil || abb.root == nil {
		return 0
	}
	s := s.CrearPilaDinamica[*nodoABB[K, V]]()
	s.Apilar(abb.root)
	count := 0
	for !s.EstaVacia() {
		n := s.Desapilar()
		if l := n.left; l != nil {
			if l.left == nil && l.right != nil {
				count++
			}
			s.Apilar(l)
		}
		if r := n.right; r != nil {
			if r.right == nil && r.left != nil {
				count++
			}
			s.Apilar(r)
		}
	}
	return count
}

// o(n) itero todos los nodos

// 10. Verdadero o Falso
/*
a. Si dos árboles binarios tienen el mismo recorrido inorder, entonces tienen la misma estructura
Falso. El in-order no conserva el orden relativo de los elementos o nodos, por ende pueden existir muchas diferentes estructuras con el mismo in-order.
Ej. Insertar: 10 6 5 11 y 10 5 6 11
b. Si dos árboles binarios tienen el mismo recorrido preorder, entonces tienen la misma estructura.
FALSA. El recorrido preorder (raíz, izquierda, derecha) tampoco determina la estructura si no sabemos dónde terminan las ramas vacías.

c. Si dos árboles binarios de búsqueda (e idéntica función de comparación) tienen el mismo recorrido preorder, entonces tienen la misma estructura.
Verdadero. El pre-order si conserva el orden relativo de los elementos desde la raíz, razón por la cual se puede reconstruir un árbol binario a partir de tanto un recorrido pre-order como post-order, cosa que con el in-order no sucede.
El primer elemento del recorrido es la raíz mientras que los menores están en el subárbol izquierdo y los mayores en el derecho, cosa que se puede hacer recursivamente para construir el único árbol posible
*/

// 11. Implementar una primitiva para el ABB, que reciba el ABB y devuelva una lista con las claves del mismo, ordenadas tal que si insertáramos las claves en un ABB vacío (con la misma función de comparación), dicho ABB tendría la misma estructura que el árbol original. ¿Qué tipo de recorrido utilizaste? Indicar y justificar el orden de la primitiva.
// Uso preorder porque permite conocer el orden relativo de los elementos, al dar cuenta de que cuál es el subárbol izquierdo y el derecho a partir de una raíz dada.
func (bst *abb[K, V]) Claves() []K {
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
func (bst *abb[K, V]) ClavesRecursivo() []K {
	keys := make([]K, 0)
	if bst == nil || bst.root == nil {
		return keys
	}
	bst.root.clavesPreOrder(&keys)
	return keys
}
func (n *nodoABB[K, V]) clavesPreOrder(keys *[]K) {
	if n == nil {
		return
	}
	*keys = append(*keys, n.key)
	n.left.clavesPreOrder(keys)
	n.right.clavesPreOrder(keys)
}

// 12. Implementar una primitiva para el AB que reciba dos arreglos (o listas) de cadenas. El primer arreglo corresponde al preorder de un árbol binario. El segundo al inorder del mismo árbol (ambos arreglos tienen los mismos elementos, sin repetidos). La función debe devolver un árbol binario que tenga dicho preorder e inorder. Indicar y justificar el orden de la primitiva (tener cuidado con este punto). Considerar que la estructura del árbol binario es:

func ConstruirArbol[K, V comparable](preorder, inorder []K) *nodoABB[K, V] {
	return construir[K, V](preorder, inorder)
}

func construir[K, V comparable](preorder, inorder []K) *nodoABB[K, V] {
	if len(preorder) == 0 {
		return nil
	}

	root := nodoABB[K, V]{key: preorder[0]}
	iRoot := 0
	for root.key != inorder[iRoot] {
		iRoot++
	}
	leftInorder := inorder[:iRoot]
	rightInorder := inorder[iRoot+1:]

	leftPreorder := preorder[1 : 1+len(leftInorder)]
	rightPreorder := preorder[1+len(leftInorder):]

	root.left = construir[K, V](leftPreorder, leftInorder)
	root.right = construir[K, V](rightPreorder, rightInorder)

	return &root
}

// 13. Implementar una función que reciba un arreglo ordenado y devuelva un arreglo o lista con los elementos en orden para ser insertados en un ABB, de tal forma que al insertarlos en dicho orden se asegure que el ABB quede balanceado. ¿Cómo cambiarías tu resolución si en vez de querer guardarlos en un ABB se fueran a insertar en un AVL?

func comoInsertar[K comparable](ordArr []K) []K {
	res := make([]K, len(ordArr))
	_comoInsertar(ordArr[:], &res)
	return res
}

func _comoInsertar[K comparable](ordArr []K, arr *[]K) {
	l := len(ordArr)
	if l == 0 {
		return
	}
	*arr = append(*arr, ordArr[l/2])
	_comoInsertar(ordArr[:l/2], arr)
	_comoInsertar(ordArr[l/2+1:], arr)
}

// para un AVL, el orden de inserción no afecta el estado de balanceo final, sin embargo, un orden acertado como el propuesto anteriormente puede reducir la cantidad de rotaciones necesarias para balancear el árbol, lo que va a mejorar el rendimiento (asimptóticamente seguira siendo o(n * logn))

// 14. Determinar cómo es el Árbol cuyo pre order es EURMAONDVSZT, e in order es MRAUOZSVDNET, e indicar su recorrido post order.
/*
          E
         / \
        U   T
       / \
      R   O
     / \   \
    M  A    N
           /
          D
         /
        V
       /
      S
     /
    Z
postorder: marzsvdnoute
como reconstruir (raiz -> arbol izq -> arbol der):
busco raiz en inorder. a su izquierda, subarbol izq y derecha subarbol derecho.
pongo raiz y divido array de inorder en derecha e izq.
Repito en los dos nuevos subarreglos

Preorder: EUT
Inorder: UET
Busco E (1° preorder) en inorder: [U] y [T]
	E
   / \
  U   T

pre: [EUROT]
in: [RUOET]
E raíz -> izq [RUO] der [T]. Divido el preorder en [URO] y [T]
pre restante: [URO] -> busco U en inorder
[R] U [O]

se obtiene
          E
         / \
        U   T
       / \
      R   O


Postorder + inorder:
Postorder: [subárbol izquierdo, subárbol derecho, raíz]
Inorder: [subárbol izquierdo, raíz, subárbol derecho]
El procedimiento es el mismo, salvo que:
El último elemento del postorder es la raíz.
Luego dividís el inorder igual que antes.
Pero debés construir primero el subárbol derecho, ya que el postorder se recorre al revés (raíz → derecha → izquierda).
*/

// 15. En un árbol binario, dado un nodo con dos hijos, explicar por qué su predecesor en el recorrido inorder no puede tener hijo derecho, y que su sucesor (también, en el recorrido inorder) no puede tener hijo izquierdo.
// Predecesor en in order: el más a la derecha del subárbol izquierdo desde una raíz dada. Entonces si tuviese un hijo derecho, este no sería el más 'diestro', sino su hijo de derecho. Cabe aclarar que el predecesor es el más 'diestro' de los 'izquierdistas' por el recorrido Left-Myself-Right entonces considerando el subárbol izquierdo desde una raiz dada, el último en recorrerse va a hacer el más a la derecha, y en si mismo, el que estará "al lado" en el arreglo del inorder.
// Lo mismo aplica para el sucesor pero en sentido inverso. El sucesor es el más 'izquierdista' de los 'diestros', dado que el que estará a la derecha en el arreglo del recorrido in-order será el primero en visitarse dentro del subárbol derecho (el que más a la izquierda esta)

// 16. Implementar en Go una primitiva de ABB (DiccionarioOrdenado) que funcione como un iterador interno que haga un recorrido por niveles inverso. Es decir, que visite los elementos del nivel más inferior hasta la raiz. Para el ABB cuyo preorder es 5, 2, 1, 3, 4, 7, 9 (comparación numérica habitual), el recorrido debe ser: 4, 9, 3, 1, 7, 2, 5. En el 4to nivel está sólo el 4. En el 3er nivel están el 1, 3 y 9 pero hay que leerlos de derecha a izquierda. Luego en el 2do el 2 y 7 con la misma lógica, y finalmente la raíz 5 al final. Indicar y justificar la complejidad de la primitiva implementada.

func (a *abb[K, V]) RecorridoNivelesInverso(visit func(k K, v V) bool) {
	if a.root == nil {
		return
	}

	q := q.CrearColaEnlazada[*nodoABB[K, V]]()
	p := s.CrearPilaDinamica[*nodoABB[K, V]]()

	q.Encolar(a.root)

	for !q.EstaVacia() {
		nodo := q.Desencolar()

		// Apilamos para invertir el orden final
		p.Apilar(nodo)

		// Encolamos primero el hijo izquierdo y luego el derecho
		// pero para obtener derecha→izquierda al desapilar,
		// debemos encolar primero el izquierdo.
		if nodo.left != nil {
			q.Encolar(nodo.left)
		}
		if nodo.right != nil {
			q.Encolar(nodo.right)
		}
	}

	// Desapilamos: obtenemos niveles de abajo→arriba y derecha→izquierda
	for !p.EstaVacia() {
		nodo := p.Desapilar()
		visit(nodo.key, any(nodo.value).(V))
	}
}

// 17. Implementar una primitiva del ABB que dado un valor entero M, una clave inicial inicio y una clave final fin, se devuelva una lista con todos los datos cuyas claves estén entre inicio y fin, que estén dentro de los primeros M niveles del árbol (considerando a la raíz en nivel 1). Indicar y justificar la complejidad temporal.

func (a *abb[K, V]) ClavesRango(inicio, fin K, nivel int) []K {
	keys := make([]K, 0)
	if a == nil || a.root == nil || nivel == 0 {
		return keys
	}
	a.root.clavesRango(&keys, a.functionCmp, inicio, fin, 1, nivel)
	return keys
}

func (n *nodoABB[K, V]) clavesRango(keys *[]K, cmp func(a, b K) int, i, f K, curNiv, maxNiv int) {
	if n == nil || curNiv > maxNiv {
		return
	}
	greaterThanMin := cmp(n.key, i) >= 0
	smallerThanMax := cmp(n.key, f) <= 0
	if greaterThanMin {
		n.left.clavesRango(keys, cmp, i, f, curNiv+1, maxNiv)
	}
	if greaterThanMin && smallerThanMax {
		*keys = append(*keys, n.key)
	}
	if smallerThanMax {
		n.right.clavesRango(keys, cmp, i, f, curNiv+1, maxNiv)
	}
}

// 18. Realizar un seguimiento de las siguientes operaciones sobre un ABB, cuyo estado inicial parte del preorder ["Elefante", "Abeja", "Burro", "Águila", "Camello", "Dromedario", "Gato", "Foca", "Orangután"] (con función de comparación alfanumérica): Guardar("Cangrejo"), Borrar("Elefante"), Borrar("Gato"), Guardar("Lagarto"), Borrar("Águila").
