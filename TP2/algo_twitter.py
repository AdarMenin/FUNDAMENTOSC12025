from __future__ import annotations
import sys
from typing import Union, Optional, Dict

# typing and __future__ authorised and recommended by M. 'beast' Scakosky

NUMERO_INVALIDO = "Numero de tweet invalido."
NO_ENCONTRADOS = "No se encontraron tweets."
INPUT_INVALIDO = "Input invalido."
FIN = "Finalizando..."
RESULTADOS_BUSQUEDA = "Resultados de la busqueda:"
TWEETS_ELIMINADOS = "Tweets eliminados:"
ATRAS = "**"
MENU = """Seleccione una opción:
1. Crear Tweet
2. Buscar Tweet
3. Eliminar Tweet
4. Salir
>>> """
CREATE_TWEET_INPUT_PROMPT = "Ingrese el tweet a almacenar:\n>>> "
SEARCH_TWEET_INPUT_PROMPT = "Ingrese la/s palabra/s clave a buscar:\n>>> "
ELIMINATE_ID_INPUT_PROMPT = (
    "Ingrese los números a eliminar (e.g: 1, 2-3, 4, 1-4):\n>>> "
)
SPANISH_ACCENTS = {
    "á": "a",
    "é": "e",
    "í": "i",
    "ú": "u",
    "ó": "o",
    "ä": "a",
    "ë": "e",
    "ï": "i",
    "ü": "u",
    "ö": "o",
    "ñ": "n",
    "â": "a",
    "ê": "e",
    "î": "i",
    "û": "u",
    "ô": "o",
}

TWEET_DATABASE = "tweet_database"
CURRENT_TWEET_ID = "current_tweet_id"
INDEXING_TOKENS = "indexing_tokens"
MIN_TOKEN_LENGTH = 3

OPTION_CREATE_TWEET = "1"
OPTION_FIND_TWEET = "2"
OPTION_ELIMINATE_TWEET = "3"
OPTION_END_SESSION = "4"


# ------------------------------    1   ------------------------------ #
def create_tweet(state: Dict[str, Union[Dict, int]]):
    """Esta función recibe un solo argumento, el estado actual de 'state'.
    Asimismo pide al usuario que ingrese un texto, que si validado, será
    guardado dentro de state en otro diccionario por la función save_tweet()
    . La respuesta ** vuelve al menu principal y reinicia el ciclo de Main"""
    while True:
        user_input = input(CREATE_TWEET_INPUT_PROMPT)
        if user_input == ATRAS:
            return None
        normalised_tweet = normalise_text(user_input)
        if is_empty_string(normalised_tweet):
            print(INPUT_INVALIDO)
        else:
            tweet = user_input
            break
    save_tweet(state, tweet)
    tokens = create_tokens_for_text(normalised_tweet)
    save_tweet_tokens(state, tokens)

    state[CURRENT_TWEET_ID] += 1
    return None


def save_tweet(state: Dict[str, Union[Dict, int]], tweet: str):
    """La función recibe una cadena de texto tweet que se guardará en un
    diccionario dentro del diccionario State y en el proceso,
    se asignará un número único de identificación a ese tweet ingresado
    como parámetro"""
    id_count = state[CURRENT_TWEET_ID]
    state[TWEET_DATABASE][id_count] = tweet
    print(f"OK {id_count}")


# ------------------------------    2   ------------------------------ #
def find_tweet(state: Dict[str, Union[Dict, int]]) -> Optional[set[int]]:
    """Esta función recibe el diccionario 'state'. El usuario ingresa un
    string, que, en caso ideal, son caracteres alfanúmericos con los que crear
    tokens y buscar las coincidencias con los tweets ya guardados. La
    función llama a show_search_results que, como su nombre lo dice, imprimirá
    el resultado de la búsqueda, es decir, los IDs y el contenido si
    existieron coincidencias. En caso contrario, se le comentará al cliente
    que no se encontraron resultados para sus palabras claves.

    Si hubo coincidencias positivas, se devolverá un set de números enteros
    con los IDs encontrados, sino, una instancia None que indica VOLVER
    o ATRAS hacia el Menú principal (ciclo de Main)"""
    while True:
        user_input = input(SEARCH_TWEET_INPUT_PROMPT)
        if user_input == ATRAS:
            return None  # go back to main menu
        normalised_input = normalise_text(user_input)

        if is_empty_string(normalised_input):
            print(INPUT_INVALIDO)
            continue
        break

    keywords = normalised_input.split()
    tokens = state[INDEXING_TOKENS]
    matches_ids = set()

    list_keyword_sets = []
    for keyword in keywords:
        # if one keyword -> ONE iteration
        temp_result = tokens.get(keyword)
        if temp_result is None:
            print(NO_ENCONTRADOS)
            return None
            # if one keyword isn't in inversed_index, we already know that
            # there are no tweets which will have all entered keywords (it may be only 1)
        list_keyword_sets.append(set(temp_result))

    final_subset = list_keyword_sets[0]
    if len(list_keyword_sets) > 1:  # 2+ keyword search = 2+ sets of id matches
        for subset in list_keyword_sets[1:]:
            final_subset = final_subset & subset  # intersection of sets
    matches_ids.update(final_subset)

    if len(matches_ids) == 0:
        print(NO_ENCONTRADOS)
        return None  # no matches found

    show_search_results(state, matches_ids)
    return matches_ids


# ------------------------------    3   ------------------------------ #
def eliminate_tweet(state: Dict[str, Union[Dict, int]]):
    """Esta función llama a la función find_tweet() de la cual se obtiene un
    set de IDs de tweets cuyo contenido se mostrará por stdout y se pedirá al usuario que
    decida cuales quiere borrar. Si los IDs ingresados cumplen con las normas
    del contrato, se procederá a eliminarlos, sino se reitera el proceso
    """
    id_matches = find_tweet(state)
    if id_matches is None:
        return None  # No results found / ** --> None (restart Main cycle)
    verified_ids = request_valid_ids_to_eliminate(id_matches)
    if verified_ids is None:  # ** fue la respuesta
        return None

    print(TWEETS_ELIMINADOS)
    for id in verified_ids:
        content = state[TWEET_DATABASE][id]
        print(f"{id}. {content}")
        # id_and_contents -> List of lists of form [id, content]

    remove_tokens(state, verified_ids)
    remove_tweets_database(state, verified_ids)
    return None


def request_valid_ids_to_eliminate(ids: set[int]) -> Optional[set[int]]:
    # Optional: Union[x, None]
    """Esta función recibe un set de IDs de tweets y los compara con los
    supuestos números ingresados por el usuario. Si estos números coinciden con
    alguno de los IDs en ids: Set[int], se devolverá otro set que representaría
    la intersección entre ambos, o simplemente, los números ingresados por el usuario
    Este nuevo set remite a los IDs de tweets a borrar.
    En caso que se desea volver al menu principal, el usuario ingresa
    "**", devolviendo None.
    Si el texto ingresado por el usuario no cumple con las reglas de formato,
    o carece de intersección con los IDs de la búsqueda, se pediran nuevos
    números."""
    while True:
        erasing_ids = set()
        user_input = input(ELIMINATE_ID_INPUT_PROMPT)
        if user_input == ATRAS:
            return None
        try:
            for entry in user_input.split(","):
                entry = entry.strip()
                if "-" in entry:
                    a, b = entry.split("-")
                    minimum_of_range, maximum_of_range = int(a), int(b)
                    if minimum_of_range > maximum_of_range:  # Admits 2-2, 3-3
                        raise ValueError
                    erasing_ids.update(range(minimum_of_range, maximum_of_range + 1))
                    continue
                erasing_ids.add(int(entry))
        except ValueError:
            print(INPUT_INVALIDO)
            continue
        if erasing_ids.issubset(ids):
            break
        print(NUMERO_INVALIDO)
    return erasing_ids


def remove_tweets_database(state: Dict[str, Union[Dict, int]], ids: set[int]):
    """Esta función recibe un set de IDs de tweet ya verificados, a partir de
    los cuales se eliminarán aquellos tweets del diccionario general (state)
    cuyos ID coincidan con el argumento."""
    for id in ids:
        state[TWEET_DATABASE].pop(id)
        # it will append one or more lists of [ID, CONTENT]
        # removed_tweets will look like: = [[ID,CONTENT], [ID_n, CONTENT_n]]


def remove_tokens(state: Dict[str, Union[Dict, int]], ids: set[int]):
    """Esta función es la responsable de eliminar los valores (IDs) de cada
    token del diccionario de índice inverso en 'state', acorde al 2° parámetro dado al
    ejecutarla. El segundo parámetro es una set de los número de identificación
    de los tweets a eliminar."""

    for id in ids:
        tweet = state[TWEET_DATABASE].get(id)
        tokens = create_tokens_for_text((normalise_text(tweet)))
        for token in tokens:
            if len(state[INDEXING_TOKENS][token]) == 1:
                state[INDEXING_TOKENS].pop(token)
            # erase the pair key-value entirely
            else:
                state[INDEXING_TOKENS][token].remove(id)
            # IF MORE THAN ONE ID IN [TOKEN], JUST ERASE SPECIFIED ID FROM LIST

    # POS-CORRECCIÓN: ví tu sugerencia pero a mi me es más fácil entender esta opción <3


# ------------------------------    4   ------------------------------ #
def end_session():
    """Esta función será llamada si el usuario previamente ingresa "4", que
    finaliza la ejecución del archivo en cuestión, devolviendo un
    ExitCode de 0, porque la finalización fue programada (apoptosis
    informática)"""
    print(FIN)
    sys.exit(0)


# ------------------------------   RECURSIVE   ------------------------------ #
def show_search_results(state: Dict[str, Union[Dict, int]], ids: set[int]) -> None:
    """Esta función recibe un set de IDs como resultado de la búsqueda, e
    imprime por stdout los ids y el contenido de los tweets."""
    print(RESULTADOS_BUSQUEDA)
    for id in ids:
        tweet_content = state[TWEET_DATABASE].get(id)
        print(f"{id}. {tweet_content}")


# ------------------------------   LOGIC   ------------------------------ #
def is_empty_string(text: str) -> bool:
    """Esta función recibe un texto cualquiera y verifica que no sea una cadena vacía o
    compuesta únicamente por 'whitespaces'. Devuelve True si estuviera vacía, False, en
    caso contrario."""
    if len(text.split()) == 0:
        # empty text: only whitespaces
        return True
    return False


def normalise_text(text: str) -> str:
    """Normaliza el texto ingresado EN ESPAÑOL (acentos), es decir, quita
    caracteres especiales y decapitaliza. Devuelve el mensaje original y
    el ya normalizado
    """
    list_normalised_characters = []
    for c in text.strip().lower():
        if c in SPANISH_ACCENTS:
            list_normalised_characters.append(SPANISH_ACCENTS[c])
        elif c == " " or c.isalnum():
            list_normalised_characters.append(c)
    normalised_text = "".join(list_normalised_characters)
    """Aclaración POS-CORRECIÓN: CAMBIE EL temp_str += POR UNA LISTA Y JOINS PORQUE ERA
    MUCHO MÁS EFICIENTE QUE CREAR CADA VEZ UN NUEVO STRING"""
    return normalised_text


def create_tokens_for_text(normalised_text: str) -> set[str]:
    """Esta función recibe un texto ya normalizado (sin caracteres especiales o
    acentos) y devuelve un set de los posibles tokens de 3 o más caracteres.
    N es una constante global que refiere a la mínima longitud de un TOKEN"""
    words = normalised_text.split()
    tokens = set()
    for word in words:
        if len(word) <= MIN_TOKEN_LENGTH:
            tokens.add(word)
            continue
        for i in range(len(word) - (MIN_TOKEN_LENGTH - 1)):
            for j in range(i + MIN_TOKEN_LENGTH, len(word) + 1):
                tokens.add(word[i:j])
    return tokens


def save_tweet_tokens(state: Dict[str, Union[Dict, int]], tokens: set[str]):
    """Esta función recibe un set de tokens de un tweet, y
    modifica el diccionario indexing_tokens dentro de
    'state', recibido como argumento. La clave será un token del tweet
    mientras que el valor será el (si ya existían) o los IDs de los tweets
    que contengan ese token.
    Finalmente devuelve el modificado diccionario general 'state'."""

    for token in tokens:
        state[INDEXING_TOKENS][token] = state[INDEXING_TOKENS].get(token, [])
        state[INDEXING_TOKENS][token].append(
            state[CURRENT_TWEET_ID]
        )  # USE GLOBAL ID NUMBER


MENU_OPTIONS = {
    OPTION_CREATE_TWEET: create_tweet,
    OPTION_FIND_TWEET: find_tweet,
    OPTION_ELIMINATE_TWEET: eliminate_tweet,
    OPTION_END_SESSION: end_session,
}


def verify_input_from_menu() -> str:
    """Esta función se encarga de pedir al cliente que ingrese un número
    dispuesto en el menu de opciones, y verificarlo. Devuelve un
    string que refiere a la opción del MENU ya validada"""
    user_input = input(MENU)
    while user_input not in MENU_OPTIONS:
        print(INPUT_INVALIDO)
        user_input = input(MENU)
    return user_input


def main():
    """La función main se encarga del control de tránsito general del archivo.
    Su algoritmo se sostiene en un ciclo infinito hasta que el usuario ingrese
    el valor "4", finalizando la ejecución del programa por la función
    end_session(). Main instanciará un diccionario con tres objetos:
    un diccionario para el almacenamiento en memoria de los tweets y sus IDs,
    otro diccionario para los tokens de los tweets guardados, elemento
    esencial para la búsqueda de tweets guardados, y un objeto de clase int
    que refiere a la cuenta global de tweets, es decir, el número de ID
    Con cada nuevo ciclo, se generará una cadena de funciones que depende
    del número ingresado por el cliente, donde se 'actualizará' el
    objeto diccionario 'state' y sus pares clave-valor"""
    state = {TWEET_DATABASE: {}, CURRENT_TWEET_ID: 0, INDEXING_TOKENS: {}}
    while True:
        user_input = verify_input_from_menu()
        if user_input == OPTION_END_SESSION:
            MENU_OPTIONS[user_input]()
        MENU_OPTIONS[user_input](state)


if __name__ == "__main__":
    main()
