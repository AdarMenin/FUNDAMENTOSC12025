package assigns

import (
	hash "tdas/diccionario"
	l "tdas/lista"

	constraints "golang.org/x/exp/constraints"
)

/* ejercicio propuesto:
Para un hash cerrado, implementar una primitiva func (hash hashCerrado[K, V]) Claves() Lista[K] que reciba un hash y devuelva una lista con sus claves, sin utilizar el iterador interno.

Repetir lo mismo para un hash abierto.

Implementar de nuevo la operación, en este caso como una función. */

func (h *hashCerrado[K, V]) Claves() l.Lista[K] {
	var keys l.Lista[K]
	pairsSeen := 0
	for _, cell := range h.table {
		if cell.state == OCCUPIED {
			pairsSeen++
			keys.InsertarPrimero(cell.key)
		}
		if pairsSeen >= int(h.occupied) {
			break
		}
	}
	return keys
}

func (h *openHash[K, V]) Claves() l.Lista[K] {
	var keys l.Lista[K] // CrearLista()
	pairsSeen := 0
	for _, list := range h.table {
		for iter := list.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
			pairsSeen++
			keys.InsertarPrimero(iter.VerActual().key)
		}
		if pairsSeen >= int(h.pairs) {
			break
		}
	}
	return keys
}

func Claves[K, V any](h hash.Diccionario[K, V]) l.Lista[K] {
	var keys l.Lista[K] // CrearLista()
	appendKeys := func(key K, val V) bool {
		keys.InsertarUltimo(key)
		return true
	}
	h.Iterar(appendKeys)
	return keys
}

// 4
/*
a. Mostrar el resultado de las siguientes operaciones tanto para un hash cerrado como para un hash abierto, ambos de capacidad 9 e inicialmente vacíos (los números son también el resultado de la función de hashing): insertar 17, insertar 22, insertar 35, borrar 17, insertar 52, insertar 54.

17 % 9 = 8 -> tabla[8] = hashfield{key: 17, val: ?, state OCCUPIED}
Módulo para restringir al tamaño de la tabla, luego asignar en el lugar correspondiente. Si llegará a estar ocupado, pasar al siguiente, sino reemplazar valores (se reusan las celdas borradas).
En el caso del hash abierto, será semejante, sólo que en vez de reemplazar los datos dados (key, val) en una celda del arreglo, se va a esa posición y se inserta en la lista el elemento

b. Tras estas inserciones ¿qué pasos hay que seguir para verificar si el 70 pertenece al hash?
Hash(70) -> 70 -> 70 % 9 = 7
vamos a la a lista en la posición 7 (8°), si no está vacía, la recorremos con un iterador para verificar si el 70 esta presente. Si lo esta, es decir, hay un HashField con esa clave, devolvemos true, en caso contrario, faloso

c. Posteriormente se realizan más inserciones. ¿Cuándo redimensionaría cada hash? ¿Qué pasos hay que seguir para hacerlo?
En el hash cerrado: factor de redimensión siendo (ocupados + borrados) / capacidad >= factor (~0.7).
Si hubiera que redimensionar, se llevaran a cabo los siguientes pasos: se crea una nueva tabla con el doble (factor * capacidad) de la capacidad actual. Luego se recorre la tabla vieja, si la celda está ocupada, se re-hashea la clave de la celda y se reinserta en la nueva tabla con el procedimiento ya descrito. Se reestablecen los contadores de ocupados, borrados y se actualiza la capacidad en el proceso

En el hash abierto es semejante sólo que no hay celdas borradas a ignorar. Se recorre cada lista de la tabla y se lleva a cabo el mismo proceso: re-hashear la clave, calcular la posición usando el resto / módulo, y se inserta en la lista dada.
*/

// 5. Implementar una función de orden O(n) que dado un arreglo de n números enteros devuelva true o false según si existe algún elemento que aparezca más de la mitad de las veces. Justificar el orden de la solución.
func majority(arr []int) bool {
	h := hash.CrearHash[int, int](func(a, b int) bool { return a == b })
	for _, v := range arr {
		h.Guardar(v, h.Obtener(v)+1)
	}
	cap := cap(arr)
	for iter := h.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		_, v := iter.VerActual()
		if v >= cap+1 {
			return true
		}
	}
	return false
}

// o(n). Se recorre el arreglo con n elementos haciendo operaciones o(1) amortizadas, para finalmenter recorrer el Diccionario usada, que en el peor de los casos tiene N pares de clave-valor: O(1) * n + o(n) = o(2n) = o(n)

// 6. Asumiendo que se tiene disponible una implementación completa del TDA Hash, se desea implementar una función que decida si dos Hash dados representan o no el mismo Diccionario. Considere para la solución que es de interés la mejor eficiencia temporal posible. Indique, para su solución, eficiencia en tiempo y espacio. Nota: Dos tablas de hash representan el mismo diccionario si tienen la misma cantidad de elementos; todas las claves del primero están en el segundo; todas las del segundo, en el primero; y los datos asociados a cada una de esas claves son iguales (se pueden comparar los valores con “==”).
func areEqualMaps[K, V comparable](h1, h2 hash.Diccionario[K, V]) bool {
	if h2.Cantidad() != h1.Cantidad() {
		return false
	}
	for iter := h1.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		k1, v1 := iter.VerActual()
		if !h2.Pertenece(k1) {
			return false
		}
		if v2 := h2.Obtener(k1); v1 != v2 {
			return false
		}
	}
	return true
}

// 7.Implementar el TDA MultiConjunto. Este es un Conjunto que permite más de una aparición de un elemento, por lo que eliminando una aparición, el elemento puede seguir perteneciendo. Dicho TDA debe tener como primitivas: CrearMulticonj[K](), Guardar(elem K), Pertenece, Borrar
type multiConjunto[K comparable] struct {
	h hash.Diccionario[K, int]
}

func (mc *multiConjunto[K]) Guardar(elem K) {
	if mc.h.Pertenece(elem) {
		mc.h.Guardar(elem, mc.h.Obtener(elem)+1)
	} else {
		mc.h.Guardar(elem, 1)
	}
}

func (mc *multiConjunto[K]) Pertenece(elem K) bool {
	return mc.h.Pertenece(elem)
}

func (mc *multiConjunto[K]) Borrar(elem K) bool {
	if !mc.Pertenece(elem) {
		return false
	}
	appa := mc.h.Obtener(elem)
	if appa <= 1 {
		mc.h.Borrar(elem)
	} else {
		mc.h.Guardar(elem, mc.h.Obtener(elem)-1)
	}
	return true
}

type MultiConjunto[K comparable] interface {
	Guardar(elem K)
	Pertenece(elem K) bool
	Borrar(elem K) bool
}

func CrearMulticonj[K comparable]() MultiConjunto[K] {
	return &multiConjunto[K]{h: hash.CrearHash[K, int](func(a, b K) bool { return a == b })}
}

// 8:
/*
Se tiene un hash que cuenta con una función de hashing que, recibida una clave, devuelve la posición de su inicial en el abecedario. La capacidad inicial del hash es 26. Para los puntos B, C y D indicar y justificar si las afirmaciones son verdaderas o falsas. Se puede considerar que todas las claves serán palabras (sólo se usan letras para las claves).
a. Mostrar cómo quedan un hash abierto y un hash cerrado (sólo el resultado final) tras guardar las siguientes claves: Ambulancia (0), Gato (6), Manzana (12), Ananá (0), Girasol (6), Zapato (25), Zapallo (25), Manzana (12), Bolso (1). Aclaración: No es necesario hacer una tabla de 26 posiciones, lo importante es que quede claro en cuál posición está cada elemento.
-

b. En un hash abierto con dicha función de hashing, se decide redimensionar cuando la cantidad alcanza la capacidad (factor de carga = 1). El rendimiento de hash_obtener() es mejor en este caso respecto a si se redimensionara al alcanzar un factor de carga 2.
Verdadero: Hash_obtener() será mejor dado que la complejidad de obtener está dada por o(k) siendo k los elementos en la lista, y dado que el factor de carga determina la cantidad de elementos que hay en promedio en cada lista, o(1) es mejor que o(2). Sin embargo, en términos generales dado que las redimensiones son costosas y hacerlo cuando cada lista tiene en promedio tan solo un elemento es excesivo y creo que de hecho, en términos amortizados, reduce la eficiencia en comparación con un factor de carga de 2.

c. En un hash cerrado con dicha función de hashing, si se insertan n + 1 claves diferentes (considerar que se haya redimensionado acordemente), n con la misma letra inicial, y 1 con otra distinta, en el primer caso Obtener() es O(n) y en el segundo siempre O(1).
Falso: asumiendo que la función de hashing se mantiene de la misma forma, es decir que de la posición en el alfábeto, y no se modifique (amplie) al extender la capacidad inicial, se tendrán n+1 elementos contiguos que si darán una complejidad en el peor de los casos de o(n) para Obtener(). En cambio, sólo se tendrá un O(1) para la palabra con una primera letra diferente si está tiene un hash menor a las n + 1 palabras. En caso contrario, mantendrá un o(n)
d. En un hash abierto con dicha función de hashing, si se insertan n + 1 claves diferentes (considerar que se haya redimensionado acordemente), n con la misma letra inicial, y 1 con otra distinta, en el primer caso Obtener() es O ( n ) O(n) y en el segundo siempre O ( 1 ) O(1).a
Verdadero: las n palabras estarán en el mismo 'bucket', entonces se deberán recorrer los n elementos en el peor de los casos, dando una complejidad temporal de o(n). En cambio, como la palabra con inicial diferente estará en un bucket diferente y sólo, entonces la complejidad será o(1) dado que se recorrerá la lista tan solo un elemento
*/

// 9
/* El Ing. Musumeci quiere implementar un hash abierto, pero en el que las listas de cada posición se encuentren ordenadas por clave (se le pasa por parmámetro la función de comparación, por ejemplo strcmp). Explicar cómo mejora o empeora respecto a la versión que vemos en clase para el caso de inserciones, borrados, búsquedas con éxito (el elemento se encuentra en el hash) y sin éxito (no se encuentra).

Inserciones: o(1) en clase a o(n) en la versión propuesta dado que se va a la lista deseada con el hash de la clave, que es o(1) pero luego se llevará un proceso de "ordenamiento al estilo inserción" que en el peor de los casos es o(n)
Borrados: en el caso visto en clase, el borrado es o(k), siendo k el número promedio de elementos en las lista, que al ser insignificante (menor a 4 en general), se deprecia a o(1). En el caso propuesto, sucederá algo similar, dado que el hecho de que la lista esté ordenada no tendrá alguno. En el peor de los casos la clave a borrar es la más grande, y por ende la última en la lista, dando o(k) 
Búsqueda con éxito: o(k) en la implementación vista en clase, al igual que en la implementación propuesta. Por k siendo despreciable (menor a 4 en general), ambas expresiones terminan siendo o(1).
Búsqueda sin éxito: al igual que en la búsquedas con éxito, será o(k) por la búsqueda lineal entre los elementos de la lista o 'bucket' en la posición del hash
*/

// 10
/*
En un diccionario todas las claves tienen que ser diferentes, no así sus valores. Escribir en Go una primitiva para el hash cerrado func (dicc *hashCerrado[K, V]) CantidadValoresDistintos() int que, sin usar el iterador interno, dado un hash devuelva la cantidad de valores diferentes que almacena. Se puede suponer que el tipo V (el genérico de los valores) en este caso también es comparable, como lo son las claves. Indicar y justificar el orden del algoritmo.
*/

// sin map -> o(n * n)
// con map -> o(n)
func (h *hashCerrado[K, V]) CantidadValoresDistintos() int {
	apariciones := map[V]bool{}
	for _, field := range h.table {
		if field.state == OCCUPIED {
			apariciones[field.value] = true
		}
	}
	return len(apariciones)
}

// La diferencia simétrica entre dos conjuntos A y B es un conjunto que contiene todos los elementos que se encuentran en A y no en B, y viceversa.

func DiferenciaSimetricaDict[K comparable, V any](d1, d2 hash.Diccionario[K, V]) hash.Diccionario[K, V] {
	symDif := hash.CrearHash[K, V](func(a, b K) bool { return a == b })
	for iter := d1.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		k, v := iter.VerActual()
		symDif.Guardar(k, v)
	}
	for iter := d2.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		k, v := iter.VerActual()
		if symDif.Pertenece(k) {
			symDif.Borrar(k)
		} else {
			symDif.Guardar(k, v)
		}
	}
	return symDif
}

// o(n + k), n la cantidad de elementos del primer diccionario, y k, la del segundo, dado que itera por todos los pares de ambos diccionarios. Lo mencioando se considera lineal.

// 12 Una fábrica de pastas de Lanús le pide a alumnos de Algoritmos y Estructuras de Datos que le solucionen un problema: sus dos distribuidoras de materias primas le enviaron un hash cada una, dónde sus claves son los nombres de los productos, y sus valores asociados, sus precios. La fábrica de pastas le pide a los alumnos que le implementen una función que le devuelva un nuevo hash con la unión de todos esos productos, y en caso de que una misma materia prima se encuentre en ambos hashes, elegir la que tenga el precio más barato. Indicar y justificar el orden del algoritmo.

func joinRawMaterialsMaps[K comparable, V constraints.Ordered](d1, d2 hash.Diccionario[K, V]) hash.Diccionario[K, V] {
	rawMaterials := hash.CrearHash[K, V](func(a, b K) bool { return a == b })
	for iter := d1.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		k, v := iter.VerActual()
		rawMaterials.Guardar(k, v)
	}
	for iter := d2.Iterador(); iter.HaySiguiente(); iter.Siguiente() {
		k, v := iter.VerActual()
		if !rawMaterials.Pertenece(k) || rawMaterials.Obtener(k) > v {
			rawMaterials.Guardar(k, v)
		}
	}
	return rawMaterials
}

// o(n1 + n2) asumiendo buen funcionamiento de las primitivas del diccionario

// 13. Se quiere implementar un TDA Diccionario con las siguientes primitivas: Obtener(x) devuelve el valor de x en el diccionario; Insertar(x, y) inserta en el diccionario la clave x con el valor y (entero); Borrar(x) borra la entrada de x; Add(x, n) le suma n al contenido de x; AddAll(m) le suma m a todos los valores. Proponer una implementación donde todas las operaciones sean O(1). Justificar el orden de las operaciones.
// func (h *hashCerrado[K, V]) Add(k K, n V) {
// 	hash := hashAny(k, h.capacity)
// 	for i := hash; i != (i+1)%h.capacity; i = (i + 1) % h.capacity {
// 		cell := h.table[i]
// 		if h.equal(cell.key, k) {
// 			cell.value += n
// 			return
// 		}
// 	}
// }

/*
func (d *Diccionario[K]) Insertar(k K, v int) {
	d.h.Guardar(k, v - d.offset)
}
func (d *Diccionario[K]) Obtener(k K) int {
	return d.h.Obtener(k) + d.offset
}
func (d *Diccionario[K]) Add(k K, n int) {
	d.h.Guardar(k, d.h.Obtener(k) + n)
}
func (d *Diccionario[K]) AddAll(m int) {
	d.offset += m
}
*/

// 14. Implementar un algoritmo que reciba un arreglo desordenado de enteros, su largo (n) y un número K K y determinar en O(n) si existe un par de elementos en el arreglo que sumen exactamente K.
func DoesAnyPairSumK(arr []int, k int) bool {
	h := hash.CrearHash[int, bool](func(a, b int) bool { return a == b })
	for _, n := range arr {
		if h.Pertenece(n) {
			return true
		}
		h.Guardar(k-n, true)
	}
	return false
}
