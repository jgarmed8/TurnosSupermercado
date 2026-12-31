# Herramientas para los tests

Necesito comprobar que Juan puede cubrir las tareas obligatorias del día respetando la disponibilidad y las tareas permitidas de cada trabajador, o saber que no hay solución.

## Búsqueda de opciones

He buscado en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing) bibliotecas para comparar los resultados del reparto, marcos para organizar los casos y órdenes para ejecutarlos.

Las pruebas parten del commit `2ba337e`, en copias fuera del repositorio. Mido con [Hyperfine](https://github.com/sharkdp/hyperfine), con tres calentamientos y treinta ejecuciones. No reutilizo los resultados de los tests, pero mantengo la caché de compilación. Los tiempos se dan como media y desviación estándar.

## Biblioteca de aserciones

### Criterios

Para comprobar el reparto de los palés me interesa saber quiénes van a Granada, no el orden en el que aparecen. Descarto las bibliotecas que me obliguen a ordenar o recorrer las listas para compararlas.

Si faltan o sobran trabajadores en el reparto, quiero que la comprobación indique cuáles son, sin tener que comparar las dos listas completas.

Compararé cuánto tarda cada opción en ejecutar los casos de la HU001, ya que vuelvo a pasarlos cuando modifico el reparto.

### Pruebas

Además de las comprobaciones sin biblioteca, he probado:

- [Testify](https://github.com/stretchr/testify), con `ElementsMatch`.
- [Gomega](https://github.com/onsi/gomega), con `ConsistOf`.
- [go-testdeep](https://github.com/maxatome/go-testdeep), con `Bag`.
- [Testza](https://github.com/MarvinJWendt/testza), con `AssertSameElements`.
- [go-testpredicate](https://github.com/maargenton/go-testpredicate), con `IsEqualSet`.
- [Gocrest](https://github.com/corbym/gocrest), con `ArrayContaining`.
- [shoenig/test](https://github.com/shoenig/test), con `SliceContainsAll` en la última variante.
- [gotest.tools](https://github.com/gotestyourself/gotest.tools), con go-cmp.

Primero he comparado las listas de trabajadores. Después he adaptado también las comprobaciones del error, la longitud del reparto y las cajas, excepto con gotest.tools.

En copias del código he introducido tres errores por separado: ignorar el final de la disponibilidad, dejar la reposición pendiente y permitir que cualquier trabajador haga cualquier tarea.

Al dejar la reposición pendiente, Gocrest muestra las listas esperada y obtenida. Con `SliceContainsAll` veo que falta Diego, mientras que go-testpredicate indica también que aparece un hueco sin cubrir.

![Comparación de las aserciones cuando queda la reposición sin cubrir](capturas/aserciones-reposicion.png)

Con Testza, `AssertErrorIs` termina con un panic cuando espera un error y recibe `nil`.

![Mediciones de las bibliotecas de aserciones](capturas/aserciones-tiempos.png)

### Elección

Descarto las comprobaciones sin biblioteca y la variante de gotest.tools porque tengo que ordenar las listas o indicar cómo ordenarlas. Gocrest y la variante de shoenig/test no me dicen a la vez qué valores faltan y cuáles sobran.

Go-testpredicate tarda 152,6 ms, frente a los 198,3 ms de go-testdeep, 204,9 ms de Testza, 252,2 ms de Testify y 270,9 ms de Gomega. Elijo go-testpredicate.

`IsEqualSet` compara conjuntos. Como compruebo la longitud del reparto y los valores esperados dentro de cada grupo son distintos, si se repite uno dentro del grupo faltará otro.

## Marco de tests

### Criterios

Los casos de la HU001 parten de la misma mañana. En el caso en que solo quedan dos trabajadores en la tienda, quito a Diego y cambia el reparto esperado, pero los huecos son los mismos. Descarto los marcos que me obliguen a repetir la preparación del reparto y sus comprobaciones para cada variante.

Compararé cuánto tarda cada marco en ejecutar los mismos casos de la HU001.

### Pruebas

He probado [testing](https://pkg.go.dev/testing), [Goblin](https://github.com/franela/goblin), [GoConvey](https://github.com/smartystreets/goconvey), [GoCheck](https://github.com/go-check/check), [Testify Suite](https://github.com/stretchr/testify), [Ginkgo](https://github.com/onsi/ginkgo) y [Testcase](https://github.com/adamluzsi/testcase).

Con todos he podido reutilizar la preparación y cambiar los datos del caso en el que falta Diego. En la primera comparación testing y Goblin son los más rápidos, pero también cambian las aserciones. He repetido la prueba con las mismas aserciones de Testify para los resultados del reparto.

![Mediciones de los marcos de tests](capturas/marcos-tiempos.png)

Al permitir que cualquier trabajador haga cualquier tarea, testing muestra los fallos de los dos grupos y Goblin solo el de la tienda.

![Comparación de varios fallos en un mismo caso](capturas/marcos-varias-aserciones.png)

### Elección

Testing tarda 252,2 ± 4,0 ms y Goblin 253,1 ± 3,9 ms. Los dos permiten reutilizar la preparación y no hay una diferencia clara de tiempo. Mantengo testing porque en esta prueba veo también qué trabajadores faltan o sobran en Granada, que es lo que buscaba con las aserciones.

## Herramienta CLI para ejecutar los tests

### Criterios

Si modifico cómo se tiene en cuenta la disponibilidad de un trabajador, me interesa poder ejecutar por separado el caso en el que Luis se va antes. Descarto las órdenes que me obliguen a ejecutar todos los casos de la HU001 o a modificar el test para seleccionar ese caso.

Compararé cuánto tarda cada orden en ejecutar todos los tests del proyecto sin reutilizar sus resultados.

### Pruebas

Con [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages) y [gotestsum](https://github.com/gotestyourself/gotestsum) puedo seleccionar el caso de Luis con `-run`. Al probar el filtro de la [CLI de Ginkgo](https://onsi.github.io/ginkgo/) sobre mis tests, se ejecutaron todos los casos. Con los tests adaptados a Ginkgo sí pude seleccionar el de Luis.

![Ejecución del caso en el que Luis se marcha antes](capturas/cli-caso-luis.png)

GoConvey permite configurar el filtro, pero mantiene un servidor abierto. No he medido su tiempo. [tparse](https://github.com/mfridman/tparse) procesa la salida de `go test`, no ejecuta los tests por sí mismo.

Con los tests adaptados a Ginkgo, `go test` tarda 373,3 ± 7,9 ms y la CLI de Ginkgo 399,0 ± 6,9 ms. Con los tests del proyecto y go-testpredicate tardan 150,4 ± 3,9 ms y 165,9 ± 3,8 ms, respectivamente.

![Mediciones de las herramientas CLI](capturas/cli-tiempos.png)

### Elección

Descarto la CLI de Ginkgo para mis tests porque con el filtro que he probado no puedo ejecutar solo el caso de Luis sin adaptarlos. Tanto `go test` como gotestsum permiten hacerlo. En la primera comparación tardan 144,7 ms y 148,5 ms, respectivamente. La diferencia es pequeña y gotestsum utiliza `go test` para ejecutar los tests, así que mantengo `go test`.

Mantengo `make test` para ejecutar todos los tests.

## Comprobaciones de los tests

Cada caso crea su propio reparto, utiliza fechas fijas y no necesita servicios externos. He repetido los tests treinta veces con `-shuffle=on`. Go indica unos pocos milisegundos para la ejecución de los tests. Compruebo los resultados esperados sin calcular de nuevo el reparto ni revisar la salida a mano.

Los tests detectan los errores introducidos en la lógica del reparto. También he comprobado que se pueden ejecutar con los fuentes sin permisos de escritura.
