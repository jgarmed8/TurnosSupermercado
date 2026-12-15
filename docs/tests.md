# Herramientas para los tests

Necesito comprobar que Juan puede obtener un reparto que cubra las tareas obligatorias del día, respetando la disponibilidad y las tareas permitidas de cada trabajador, o saber que no existe una solución.

## Criterios de búsqueda

He consultado la [documentación de Go](https://pkg.go.dev/testing) y el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing). Distingo las bibliotecas de aserciones, los marcos que permiten organizar los tests y las órdenes que los ejecutan. Para estas últimas considero las que ejecutan los tests unitarios del proyecto, no las que se limitan a presentar sus resultados o a mantener un servidor abierto.

## Mediciones

Las pruebas parten del commit `697aa92`, en copias temporales fuera del repositorio. Para las aserciones y los marcos he utilizado los dos casos de `TestHU001RepartoDePales` y, para los ejecutores, todos los tests del proyecto. En ese momento se comprobaban las asignaciones manuales, los candidatos y los huecos pendientes, así que estas mediciones no corresponden al reparto actual.

He realizado las mediciones con [Hyperfine](https://github.com/sharkdp/hyperfine) en Linux, con tres calentamientos y treinta ejecuciones por opción. Los resultados se expresan como media ± desviación estándar. Con `-count=1` evito reutilizar los resultados de `go test`, manteniendo la caché de compilación. Los tiempos corresponden a la ejecución de la orden completa. Estas mediciones tienen en cuenta la rapidez, correspondiente a la F de FIRST.

## Biblioteca de aserciones

### Criterios

Las alternativas deben permitir comprobar los resultados y los errores esperados de los dos casos del reparto. Entre las que permiten realizar estas comprobaciones, comparo el tiempo de `go test -count=1`, porque es una operación que repito al modificar el código.

### Opciones

- Sin biblioteca de aserciones: 149,0 ± 3,3 ms.
- [Testify](https://github.com/stretchr/testify): 258,4 ± 5,7 ms.
- [Gomega](https://github.com/onsi/gomega): 274,7 ± 3,6 ms.

![Comparación de aserciones con la HU001](capturas/aserciones-hu001.png)

La captura original incluye también go-cmp. No lo considero una biblioteca de aserciones: compara valores, pero no marca el test como fallido por sí mismo.

### Elección

Al principio elegí Testify porque reducía la complejidad ciclomática de los tests. Tras el comentario de JJ dejé de utilizar ese criterio y volví a comparar las opciones con Hyperfine. Me quedo con las comprobaciones sin biblioteca de aserciones porque permiten comprobar los resultados que necesito y son las que menos tardan en las pruebas que he realizado.

## Marco de tests

### Criterios

Comparo cuánto tarda `go test` al ejecutar los dos casos de la HU001 con cada marco.

### Opciones

- [testing](https://pkg.go.dev/testing).
- [Ginkgo](https://github.com/onsi/ginkgo): mantengo las aserciones manuales mediante `GinkgoT()`, sin usar Gomega.
- [GoConvey](https://github.com/smartystreets/goconvey): uso sus propias aserciones. En esta opción cambia también la forma de comprobar los resultados, por lo que su tiempo no mide exclusivamente el cambio de marco.

![Comparación de marcos de test](capturas/frameworks.png)

Los tres marcos pasan los dos casos de la HU001.

### Elección

Me quedo con `testing`, que tarda 153,5 ± 5,4 ms frente a los 166,2 ± 2,3 ms de GoConvey y los 379,7 ± 4,8 ms de Ginkgo. La diferencia con GoConvey es pequeña comparada con la de Ginkgo.

## Herramienta CLI para ejecutar los tests

### Criterios

Comparo cuánto tarda cada orden en ejecutar todos los tests del proyecto sin reutilizar sus resultados.

### Opciones

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages): busca, compila y ejecuta los tests de los paquetes.
- [Ginkgo CLI](https://onsi.github.io/ginkgo/): también ejecuta los tests escritos con `testing`, sin que tenga que cambiarlos.

### Pruebas

En la copia temporal `ejecutores` están todos los tests del proyecto. He desactivado `vet` en las dos órdenes para que la comparación no incluya esa comprobación, que he realizado por separado con `go vet ./...`.

![Comparación de los ejecutores](capturas/ejecutores.png)

`go test` tarda 239,3 ± 5,5 ms y Ginkgo CLI 249,0 ± 4,6 ms. Hyperfine indica que `go test` es 1,04 ± 0,03 veces más rápido en esta prueba.

### Elección

Me quedo con `go test`. En las mediciones tarda 9,7 ms menos de media que Ginkgo CLI, aunque los tiempos son próximos. Mantengo `go test ./...` en la tarea `test` del Makefile.

## Comprobaciones de los tests

Cada caso de la HU001 crea su propio reparto y utiliza fechas fijas, siguiendo los principios de independencia y repetibilidad de FIRST.

Los tests actuales comprueban que se encuentra un reparto válido si existe, que las tareas aplazables pueden quedar pendientes, que un trabajador puede realizar tareas consecutivas y que, si no hay solución, se conservan las asignaciones anteriores.

He probado `GOFLAGS=-count=1 make test` sobre una copia de los fuentes del commit `30b9c44`, obtenida con `git archive HEAD` y sin permisos de escritura (`chmod -R a-w`). La orden terminó con código 0.
