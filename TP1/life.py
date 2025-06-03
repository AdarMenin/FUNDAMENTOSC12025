"""
Conway's Game of Life
---------------------

https://es.wikipedia.org/wiki/Juego_de_la_vida

El "tablero de juego" es una malla formada por cuadrados ("células") que se
extiende por el infinito en todas las direcciones. Cada célula tiene 8 células
vecinas, que son las que están próximas a ella, incluidas las diagonales. Las
células tienen dos estados: están "vivas" o "muertas" (o "encendidas" y
"apagadas"). El estado de la malla evoluciona a lo largo de unidades de tiempo
discretas (se podría decir que por turnos). El estado de todas las células se
tiene en cuenta para calcular el estado de las mismas al turno siguiente.
Todas las células se actualizan simultáneamente.

Las transiciones dependen del número de células vecinas vivas:

* Una célula muerta con exactamente 3 células vecinas vivas "nace" (al turno
siguiente estará viva).
* Una célula viva con 2 ó 3 células vecinas vivas sigue viva, en otro caso
muere o permanece muerta (por "soledad" o "superpoblación").
"""

mapa_base = [
    ".",
    ".",
    "#",
    ".",
    ".",
]


def main():
    """
    Función principal del programa. Crea el estado inicial de Game of Life
    y muestra la simulación paso a paso mientras que el usuario presione
    Enter.
    """
    life = life_crear(mapa_base)
    while True:
        for linea in life_mostrar(life):
            print(linea)
        print()
        leave = input("Presione Enter para continuar, CTRL+C / LEAVE para terminar: ")
        print()
        if (
            leave.lower() == "leave"
        ):  # ESTO LO AGREGUÉ PARA EVITAR SIEMPRE EL TRACEBACK CON EL CTRL C
            break
        life = life_siguiente(life)


# -----------------------------------------------------------------------------


def life_crear(mapa):
    """
    Crea el estado inicial de Game of life a partir de una disposición
    representada con los caracteres '.' y '#'.

    `mapa` debe ser una lista de cadenas, donde cada cadena representa una
    fila del tablero, y cada caracter puede ser '.' (vacío) o '#' (célula).
    Todas las filas deben tener la misma cantidad de caracteres.

    Devuelve el estado del juego, que es una lista de listas donde cada
    sublista representa una fila, y cada elemento de la fila es False (vacío)
    o True (célula).

    "..........",
    "..........",
    "..........",
    ".....#....",
    "......#...",
    "....###...",
    "..........",
    "..........","""
    state = list()
    state_temp = list()
    for row in mapa:
        for cell in row:
            if cell == ".":
                state_temp.append(False)
            elif cell == "#":
                state_temp.append(True)
            else:
                print("Caracteres invalidos. Please try again")
                continue
        # print(state_temp)
        state.append(state_temp)
        state_temp = list()
    return state


# -----------------------------------------------------------------------------


def life_mostrar(life):
    """
    Crea una representación del estado del juego para mostrar en pantalla.

    Recibe el estado del juego (inicialmente creado con life_crear()) y
    devuelve una lista de cadenas con la representación del tablero para
    mostrar en la pantalla. Cada una de las cadenas representa una fila
    y cada caracter debe ser '.' (vacío) o '#' (célula).
    """

    tablero = []
    temp_row = ""
    for sub_list in life:
        for element in sub_list:
            if element is False:
                temp_row += "."
            elif element is True:
                temp_row += "#"
        tablero.append(temp_row)
        temp_row = ""
    return tablero


# -----------------------------------------------------------------------------


def cant_adyacentes(life, f, c):
    """
    Calcula la cantidad de células adyacentes a la celda en la fila `f` y la
    columna `c`.

    Importante: El "tablero" se considera "infinito": las celdas del borde
    izquierdo están conectadas a la izquierda con las celdas del borde
    derecho, y viceversa. Las celdas del borde superior están conectadas hacia
    arriba con las celdas del borde inferior, y viceversa.
    """
    # fila --> sub-lista de "life"
    # columna --> posición dentro de la sublista
    # print(f, "///", c)
    # cell = life[f][c]

    filas = len(life)  # life=[ [false, etc], [etc] ]
    columnas = len(life[0])
    arriba = (-1, -1), (-1, 0), (-1, 1)  # (fila, columna)
    laterales = (0, -1), (0, 1)
    abajo = (1, -1), (1, 0), (1, 1)
    movimientos = arriba + laterales + abajo
    # print(movimientos)
    adyacentes = 0
    # print(life)
    lista_para_no_dobles = (
        list()
    )  # IMPLEMENTE ESTO PORQUE SI NO EN PLANOS MENORES A 3X3, SE PASABAN DOS
    # VECES UNA MISMA CELDA VECINA, ALTERANDO EL VALOR
    for (
        y,
        x,
    ) in movimientos:  # y refiere a la posición de fila, y x, la posición de columnas
        col = c + x
        fila = f + y
        if fila < 0:  # caso donde se encuentra en la primera fila de todas y habría que
            # revisar la última (board infinito); ej (-1,-1)
            fila = (
                filas - 1
            )  # también podría ser fila = filas - fila pero sería lo mismo,
            # porque el único valor es -1, si la fila era 0
        elif (
            fila == filas
        ):  # caso donde estamos en la última fila y le sumamos 1 (ejemplo 3x3:
            # fila 2 + 1, 3, tendríamos que volver a la 0)
            fila = 0

        if col < 0:
            col = columnas - 1
        elif col == columnas:
            col = 0
        # if columnas == 1 and filas == 1:
        # adyacentes = 0
        # return adyacentes
        if not ((1 <= columnas < 3) or (1 <= filas < 3)):
            # columnas > 1 and columnas < 3 ///
            # filas > 1 and filas < 3
            # EN LOS CASOS DONDE LAS DIMENSIONES SON MENORES A 3X3 SEA 4X2 5X2, O LO QUE SEA,
            # LA "DUPLICACIÓN" DE CELDAS PARA EL RECUENTO ES VITAL, EN CAMBIO }
            # EN DIMENSIONES MAYORES
            # NUNCA LA CELDA AL COSTADO VA A SER LA MISMA QUE CRUZANDO EL MAPA
            if (col, fila) in lista_para_no_dobles:
                continue

        if life[fila][col] is True:
            adyacentes += 1
        # print(col, fila)
        lista_para_no_dobles.append((col, fila))
    print(adyacentes)
    # print(lista_para_no_dobles)
    return adyacentes


# -----------------------------------------------------------------------------


def celda_siguiente(life, f, c):
    """
    Calcula el estado siguiente de la celda ubicada en la fila `f` y la
    columna `c`.

    Devuelve True si en la celda (f, c) habrá una célula en la siguiente
    iteración, o False si la celda quedará vacía.
    """
    # print(f, c)
    n = int(cant_adyacentes(life, f, c))
    if n == 3:
        return True
    if (2 <= n <= 3) and (life[f][c] is True):
        # n <= 3 and n >= 2
        return True
    return False


# -----------------------------------------------------------------------------


def life_siguiente(life):
    """
    Calcula el siguiente estado del juego.

    Recibe el estado actual del juego (lista de listas de False/True) y
    devuelve un _nuevo_ estado que representa la siguiente iteración según las
    reglas del juego.

    Importante: El "tablero" se considera "infinito": las celdas del borde
    izquierdo están conectadas a la izquierda con las celdas del borde
    derecho, y viceversa. Las celdas del borde superior están conectadas hacia
    arriba con las celdas del borde inferior, y viceversa.
    """
    # life = [[False, True, etc], [False, True, etc], etc]
    # pasar esa lista por las función de arriba (celda_siguiente) y append el
    # ooleano obtenido a nueva lista "life" con las mismas
    # dimensiones (filas, columnas) /// para eso hay que hacer un bucle
    # definido donde se itere por los valores de f y c correspondientes

    row = -1
    column = -1
    temp_cells = list()
    new_life = list()
    for fila in life:
        row += 1
        for cell in fila:
            column += 1
            temp_cells.append(celda_siguiente(life, row, column))
            # print(row, "///", column)
        column = -1
        new_life.append(temp_cells)
        temp_cells = []
    # print(new_life) // cosas de debugging
    return new_life


# -----------------------------------------------------------------------------

# Esta parte del código se ejecuta al final, asegurando que se ejecute el programa
# mediante la terminal correctamente y permitiendo que se puedan realizar
# los tests de forma automática y aislada.
if __name__ == "__main__":
    main()
