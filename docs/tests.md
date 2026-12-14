# Herramientas para los tests

Necesito comprobar que Juan puede repartir las tareas entre los trabajadores teniendo en cuenta sus horarios, las tareas que pueden hacer y las que ya tienen asignadas.

## Criterios de búsqueda

He buscado alternativas en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing) y he consultado la [documentación de Go](https://pkg.go.dev/testing). Para las aserciones comparo cuatro formas de comprobar los resultados: sin biblioteca, con funciones de aserción (Testify), con un comparador (go-cmp) y con matchers (Gomega). Para los marcos comparo `testing` con dos alternativas de estilo BDD, Ginkgo y GoConvey. En la CLI considero las órdenes que ejecutan los tests unitarios, no las que solo presentan sus resultados.

## Mediciones

Las pruebas parten del commit `697aa92`, en copias temporales fuera del repositorio. Para las aserciones y los marcos he utilizado los dos casos de `TestHU001RepartoDePales` y, para los ejecutores, todos los tests del proyecto.

He realizado las mediciones con [Hyperfine](https://github.com/sharkdp/hyperfine) en Linux, con tres calentamientos y treinta ejecuciones por opción. Los resultados se expresan como media ± desviación estándar. Con `-count=1` evito reutilizar los resultados de `go test`, manteniendo la caché de compilación. Los tiempos corresponden a la ejecución de la orden completa. Estas mediciones tienen en cuenta la rapidez, correspondiente a la F de FIRST.

## Biblioteca de aserciones

### Criterios

Comparo lo que tarda `go test -count=1` en ejecutar los dos casos de la HU001 con cada opción. En estos tests necesito comprobar los candidatos de cada hueco, los errores al intentar asignar un trabajador y los huecos obligatorios que quedan pendientes.

### Opciones

- Sin biblioteca: uso `if`, `errors.Is` y `slices.Equal`, y marco los fallos con `t.Fatal` o `t.Fatalf`.
- [go-cmp](https://github.com/google/go-cmp): uso `cmp.Diff` para comparar los candidatos y los pendientes. Mantengo los `if` para indicar los fallos. `EquateComparable` compara los punteros a los trabajadores y `EquateEmpty` hace equivalentes las colecciones vacías y `nil`, igual que `slices.Equal`.
- [Testify](https://github.com/stretchr/testify): uso `require.NoError`, `require.ErrorIs`, `require.True` y `require.Nil` en el test.
- [Gomega](https://github.com/onsi/gomega): creo el objeto con `NewWithT(t)` y uso `Expect` con matchers. Mantengo `errors.Is` y `slices.Equal` para comprobar los errores y las referencias de los trabajadores de la misma manera.

![Comparación de aserciones con la HU001](capturas/aserciones-hu001.png)

### Elección

Sin biblioteca los tests tardan 149,0 ± 3,3 ms, frente a los 173,3 ± 2,8 ms de go-cmp, los 258,4 ± 5,7 ms de Testify y los 274,7 ± 3,6 ms de Gomega.

Me quedo con las comprobaciones sin biblioteca de aserciones, ya que puedo comprobar los resultados que necesito y es la opción que menos tarda en las pruebas que he realizado.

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

He probado `GOFLAGS=-count=1 make test` sobre una copia de los fuentes del commit `f14309f`, obtenida con `git archive HEAD` y sin permisos de escritura (`chmod -R a-w`). La orden terminó con código 0.
