# Herramientas para los tests

Necesito comprobar que Juan puede obtener un reparto que cubra las tareas obligatorias del día, respetando la disponibilidad y las tareas permitidas de cada trabajador, o saber que no existe una solución.

## Búsqueda de opciones

He buscado las herramientas en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing). Distingo las bibliotecas de aserciones, los marcos que permiten organizar los tests y las órdenes que los ejecutan.

## Biblioteca de aserciones

### Criterios

Para comprobar el reparto de los palés me interesa saber quiénes van a Granada, no el orden en el que aparecen. Descarto las bibliotecas que me obliguen a ordenar o recorrer las listas para compararlas.

Si faltan o sobran trabajadores en el reparto, quiero que la comprobación indique cuáles son, sin tener que comparar las dos listas completas.

Compararé cuánto tarda cada opción en ejecutar los casos de la HU001, ya que vuelvo a pasarlos cuando modifico el reparto.

## Marco de tests

### Criterios

Los casos de la HU001 parten de la misma mañana. En el caso en que solo quedan dos trabajadores en la tienda, quito a Diego y cambia el reparto esperado, pero los huecos son los mismos. Descarto los marcos que me obliguen a repetir la preparación del reparto y sus comprobaciones para cada variante.

Compararé cuánto tarda cada marco en ejecutar los mismos casos de la HU001.

## Herramienta CLI para ejecutar los tests

### Criterios

Si modifico cómo se tiene en cuenta la disponibilidad de un trabajador, me interesa poder ejecutar por separado el caso en el que Luis se va antes. Descarto las órdenes que me obliguen a ejecutar todos los casos de la HU001 o a modificar el test para seleccionar ese caso.

Compararé cuánto tarda cada orden en ejecutar todos los tests del proyecto sin reutilizar sus resultados.
