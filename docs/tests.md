# Herramientas para los tests

Necesito comprobar que Juan puede repartir las tareas entre los trabajadores teniendo en cuenta sus horarios, las tareas que pueden hacer y las que ya tienen asignadas.

## Criterios de búsqueda

He buscado alternativas en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing) y he consultado la [documentación de Go](https://pkg.go.dev/testing). Para las aserciones comparo cuatro formas de comprobar los resultados: sin biblioteca, con funciones de aserción (Testify), con un comparador (go-cmp) y con matchers (Gomega). Para los marcos comparo `testing` con dos alternativas de estilo BDD, Ginkgo y GoConvey. En la CLI considero las órdenes que ejecutan los tests unitarios, no las que solo presentan sus resultados.

## Mediciones

Las pruebas parten del commit `697aa92`, en copias temporales fuera del repositorio. Para las aserciones y los marcos he utilizado los dos casos de `TestHU001RepartoDePales`; para los ejecutores, todos los tests del proyecto.

He medido con [Hyperfine](https://github.com/sharkdp/hyperfine) en Linux, con tres calentamientos y treinta ejecuciones por opción. `-count=1` evita reutilizar los resultados de `go test`, pero se conserva la caché de compilación. Los tiempos corresponden a la orden completa, no solo a las aserciones o al código de los tests.

## Biblioteca de aserciones

### Criterios

En los tests del reparto se comprueban varias operaciones seguidas, como añadir huecos, asignar trabajadores y consultar las tareas pendientes. Para reducir las condiciones que tengo que escribir en estos tests, comparo la complejidad ciclomática de `TestHU001RepartoDePales` con [Gocyclo](https://github.com/fzipp/gocyclo). Entre las opciones con menor complejidad, comparo el tiempo de `go test`.

### Opciones

- Sin biblioteca: uso `if`, `errors.Is` y `slices.Equal`, y marco los fallos con `t.Fatal` o `t.Fatalf`.
- [go-cmp](https://github.com/google/go-cmp): uso `cmp.Diff` para comparar los candidatos y los pendientes. Mantengo los `if` para indicar los fallos. `EquateComparable` compara los punteros a los trabajadores y `EquateEmpty` hace equivalentes las colecciones vacías y `nil`, igual que `slices.Equal`.
- [Testify](https://github.com/stretchr/testify): uso `require.NoError`, `require.ErrorIs`, `require.True` y `require.Nil` en el test.
- [Gomega](https://github.com/onsi/gomega): creo el objeto con `NewWithT(t)` y uso `Expect` con matchers. Mantengo `errors.Is` y `slices.Equal` para comprobar los errores y las referencias de los trabajadores de la misma manera.

| Opción | Complejidad del test | Tiempo medio ± desviación |
| --- | ---: | ---: |
| Sin biblioteca | 12 | 149,0 ± 3,3 ms |
| go-cmp | 12 | 173,3 ± 2,8 ms |
| Testify | 4 | 258,4 ± 5,7 ms |
| Gomega | 4 | 274,7 ± 3,6 ms |

![Comparación de aserciones con la HU001](capturas/aserciones-hu001.png)

![Complejidad de TestHU001RepartoDePales con cada opción](capturas/complejidad-hu001.png)

He cambiado a propósito los huecos obligatorios pendientes esperados de `[2]` a `[99]` en las cuatro copias. Todas detectan el fallo y vuelven a pasar al restaurar el resultado correcto.

### Elección

Me quedo con Testify. Por ejemplo, al asignar los trabajadores, `require.NoError(t, reparto.Asignar(dia, indice, trabajador))` comprueba el error y detiene el caso si falla, sin escribir un `if` y un `t.Fatal`. La complejidad medida en el test pasa de 12 a 4, aunque las comprobaciones siguen existiendo dentro de la biblioteca. A cambio, la orden tarda unos 109 ms más que sin biblioteca. Gomega obtiene la misma complejidad, pero tarda 16,3 ms más que Testify en esta medición.

En el proyecto uso `require` cuando no tiene sentido continuar el test si una operación falla y `assert` cuando puedo seguir comprobando otros resultados. Mantengo `slices.Equal` para comparar los candidatos por su referencia, ya que dos trabajadores con los mismos datos pueden ser personas distintas.

## Marco de tests

### Criterios

Comparo cuánto tarda `go test` al ejecutar los dos casos de la HU001 con cada marco.

### Opciones

- [testing](https://pkg.go.dev/testing): recorro los casos y ejecuto cada uno con `t.Run`.
- [Ginkgo](https://github.com/onsi/ginkgo): uso `RunSpecs`, `Describe` e `It`. Mantengo las comprobaciones manuales mediante `GinkgoT()`, sin usar Gomega.
- [GoConvey](https://github.com/smartystreets/goconvey): uso bloques `Convey` y sus aserciones `So` y `SoMsg`. En esta opción cambia también la forma de comprobar los resultados, por lo que su tiempo no mide exclusivamente el cambio de marco.

![Comparación de marcos de test](capturas/frameworks.png)

Los tres marcos pasan los dos casos y detectan el mismo fallo provocado en los pendientes.

### Elección

Me quedo con `testing`, que tarda 153,5 ms frente a los 166,2 ms de GoConvey y los 379,7 ms de Ginkgo en las variantes probadas.

## Herramienta CLI para ejecutar los tests

### Criterios

Comparo cuánto tarda cada orden en ejecutar todos los tests del proyecto sin reutilizar sus resultados.

### Opciones

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages): busca, compila y ejecuta los tests de los paquetes.
- [Ginkgo CLI](https://onsi.github.io/ginkgo/): también ejecuta los tests escritos con `testing`, sin que tenga que cambiarlos.

[Gotestsum](https://github.com/gotestyourself/gotestsum) ejecuta `go test` y presenta sus resultados de otra manera. No lo considero un ejecutor independiente. La orden de [GoConvey](https://github.com/smartystreets/goconvey) inicia un servidor para mostrar los resultados, por lo que tampoco la incluyo en esta comparación.

### Pruebas

En la copia temporal `ejecutores` están todos los tests del proyecto. He desactivado `vet` en las dos órdenes para que la comparación no incluya esa comprobación, que he realizado por separado con `go vet ./...`.

![Comparación de los ejecutores](capturas/ejecutores.png)

`go test` tarda 239,3 ± 5,5 ms y Ginkgo CLI 249,0 ± 4,6 ms. Hyperfine indica que `go test` es 1,04 ± 0,03 veces más rápido en esta prueba.

### Elección

Me quedo con `go test`, que tarda 239,3 ms frente a los 249,0 ms de Ginkgo CLI. Mantengo `go test ./...` en la tarea `test` del Makefile.

## Prueba de la HU001

En [`repartos_test.go`](../internal/turnos/repartos_test.go), `TestHU001RepartoDePales` comprueba dos situaciones: con tres trabajadores se cubren los dos huecos de palés y el de caja; con dos trabajadores ocupados recogiendo palés, la caja queda pendiente. La reposición queda sin cubrir en ambos casos porque puede aplazarse.

## F.I.R.S.T.

- Fast: en las comprobaciones del proyecto, `go test` muestra tiempos del paquete de entre 0,003 y 0,004 s. No es el tiempo de la orden completa medido con Hyperfine.
- Independent: cada caso de `TestAsignar` crea su propio reparto. Diez ejecuciones independientes de `go test -count=1 -shuffle=on ./...` han pasado.
- Repeatable: los tests utilizan fechas fijas, como el 24 de noviembre de 2026, sin depender de la hora del sistema.
- Self-validating: Testify marca los fallos automáticamente. Después de cada asignación, también cuando se rechaza, `TestAsignar` comprueba qué trabajador cubre cada hueco.
- Timely: el test de disponibilidad (#25) se añadió en `3ae28ed`, antes de implementar la comprobación en `29a8b2f`.
