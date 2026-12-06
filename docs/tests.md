# Herramientas para los tests

Necesito comprobar que Juan puede repartir las tareas entre los trabajadores teniendo en cuenta sus horarios, las tareas que pueden hacer y las que ya tienen asignadas.

He buscado alternativas en la [documentación de Go](https://pkg.go.dev/testing) y en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

Para hacer las pruebas he usado una copia del código en un directorio temporal. Así no añado al proyecto las dependencias de todas las herramientas que estoy comparando.

Las comparaciones de aserciones y frameworks se hicieron en Linux con Go 1.27.4 y Hyperfine 1.18.0. Las de ejecutores se han repetido con Go 1.27.1. En las mediciones he usado tres calentamientos y treinta ejecuciones. En las órdenes de `go test` he añadido `-count=1` para repetir los tests.

Hyperfine mide lo que tarda la orden completa, no solo el tiempo que tardan los tests.

## Biblioteca de aserciones

### Criterios

- Descarto las opciones que no permitan comprobar el resultado de una asignación y distinguir el error que devuelve.
- Entre las demás, me quedo con las que necesiten menos condiciones en el test y permitan saber qué ha fallado.
- Si necesitan las mismas condiciones, prefiero la que requiera menos preparación para hacer las comprobaciones.
- Si siguen siendo igual de sencillas, comparo el tiempo de ejecución.

### Opciones

Para comparar las alternativas he comprobado que un trabajador puede atender caja y que no se le puede asignar la recogida de palés si no tiene esa tarea permitida.

- Sin biblioteca de aserciones: compruebo el resultado con un `if` y el error con `errors.Is(err, ErrTareaNoPermitida)`. Si no coinciden con lo esperado, marco el fallo con `t.Errorf` o `t.Error`. Tarda 264,9 ± 7,3 ms.
- [Testify](https://github.com/stretchr/testify) (1.12.1): las comprobaciones se hacen con `assert.True(t, permitido)` y `assert.ErrorIs(t, err, ErrTareaNoPermitida)`. Tarda 379,1 ± 8,7 ms.
- [go-cmp](https://github.com/google/go-cmp) (0.7.0): es una biblioteca de comparación, no de aserciones. Uso `cmp.Diff` para comparar los resultados y sigo necesitando `errors.Is` para comprobar el error y `t.Error` para indicar el fallo. Tarda 284,5 ± 4,7 ms.
- [Gomega](https://github.com/onsi/gomega) (1.44.0): usa matchers. Para este test he usado `BeTrue()` y `MatchError(ErrTareaNoPermitida)`. Tarda 393,7 ± 6,3 ms.

![Comparación de aserciones](capturas/aserciones.png)

### Prueba con la HU001

Después de escribir los tests del reparto he vuelto a comparar las aserciones con `TestHU001RepartoDePales`, que es el test que más comprobaciones tiene.

He mantenido los dos casos de la HU001 y la comprobación de errores. Con Testify y Gomega he sustituido los tres `if` que comprobaban los candidatos, los huecos pendientes y que la reposición seguía sin cubrir.

No he vuelto a medir go-cmp porque seguiría necesitando los `if` para marcar los fallos.

También he cambiado los candidatos esperados para caja en las tres copias. Las tres detectan el fallo, indican el caso que falla y muestran los candidatos esperados y los obtenidos.

He partido del commit `70e107d` para preparar las tres copias. He medido la complejidad de `TestHU001RepartoDePales` con Gocyclo 0.6.0 y los tiempos con Hyperfine.

| Opción | Complejidad | Tiempo |
| --- | ---: | ---: |
| Sin biblioteca | 6 | 275,2 ± 7,3 ms |
| Testify | 3 | 397,6 ± 8,7 ms |
| Gomega | 3 | 406,3 ± 8,1 ms |

![Comparación de aserciones con la HU001](capturas/aserciones-hu001.png)

Con Testify puedo comprobar los candidatos de esta forma:

```go
require.True(t, slices.Equal(candidatos, caso.candidatosCaja),
    "candidatos para caja: esperados %v, obtenidos %v",
    caso.candidatosCaja, candidatos)
```

Con Gomega necesito crear primero un objeto con `gomega.NewWithT(t)`.

### Elección

En la primera prueba me quedé con las comprobaciones de Go porque eran las más rápidas. Al probar el reparto completo veo que Testify y Gomega me permiten quitar varios `if` sin dejar de comprobar los mismos resultados.

Me quedo con Testify. Aunque tarda más que las comprobaciones de Go, prefiero que los tests del reparto tengan menos condiciones. Con Gomega obtengo la misma complejidad, pero con Testify puedo hacer las comprobaciones directamente.

Uso `assert` cuando quiero seguir comprobando el resultado y `require` cuando necesito detener el test si una operación falla. Mantengo `slices.Equal` para comparar los trabajadores por su referencia.

## Framework de tests

### Criterios

- Cómo se agrupan varios casos de un mismo test y se identifica cuál falla.
- Tiempo de ejecución de los mismos casos.

### Opciones

He probado dos casos de las tareas permitidas de un trabajador: puede atender caja y no puede recoger palés. He mantenido la misma comprobación en los tres frameworks.

- [testing](https://pkg.go.dev/testing): recorro los casos con un `for` y uso `t.Run` con el nombre de cada tarea. Tarda 262,6 ± 7,3 ms.
- [Ginkgo](https://github.com/onsi/ginkgo) (2.34.0): agrupo las pruebas con `Describe` y escribo cada caso dentro de `It`. También necesito arrancar la suite con `RunSpecs`. Tarda 491,9 ± 7,9 ms.
- [GoConvey](https://github.com/smartystreets/goconvey) (1.8.1): usa bloques `Convey` que se pueden agrupar unos dentro de otros. Tarda 276,7 ± 5,0 ms.

![Comparación de frameworks](capturas/frameworks.png)

### Elección

Me quedo con `testing`. Los tiempos de GoConvey y testing son bastante cercanos. Para probar distintos trabajadores y horarios me basta con recorrer los casos con un `for` y distinguirlos con `t.Run`.

Con Ginkgo necesito arrancar la suite con `RunSpecs` y organizar los casos con `Describe` e `It`. Para los casos que he probado tarda casi el doble que `testing`.

## Herramienta CLI para ejecutar los tests

### Criterios

- Que pueda utilizarse desde make test sin dejar un servidor ejecutándose.
- Que permita ejecutar las pruebas con los fuentes en solo lectura, como se necesita en el siguiente objetivo.
- Cuánto tarda en ejecutar los mismos tests, sin utilizar resultados guardados en la caché.
- Qué información muestra cuando falla un test y si ofrece un recuento final de pruebas.

### Opciones

- [`go test`](https://pkg.go.dev/cmd/go): ejecuta los tests y muestra los fallos.
- [gotestsum](https://github.com/gotestyourself/gotestsum) (1.13.0): ejecuta `go test` y añade un resumen con el número de pruebas.
- [Ginkgo CLI](https://onsi.github.io/ginkgo/) (2.34.0): también puede ejecutar los tests escritos con `testing`, como he comprobado con este proyecto.
- [GoConvey CLI](https://github.com/smartystreets/goconvey): inicia un servidor para ver los resultados. No lo he medido porque necesito que `make test` termine al acabar las pruebas.

### Pruebas

He comparado los mismos tests del commit `9013a83` en una copia temporal. Usé Go 1.27.1 y Hyperfine 1.18.0, con tres calentamientos y treinta ejecuciones. Hice dos comparaciones por separado:

- `go test -count=1 ./...`: 259,9 ± 7,5 ms; gotestsum: 264,6 ± 7,5 ms.
- `go test -count=1 ./...`: 256,7 ± 6,1 ms; Ginkgo CLI: 263,6 ± 4,3 ms.

Las diferencias son pequeñas respecto a la variación de los tiempos, así que no voy a elegir solo por eso.

Para repetir las medidas desde la raíz del proyecto, con gotestsum 1.13.0 y Ginkgo 2.34.0 instalados:

```bash
PRUEBA=$(mktemp -d)
git archive 9013a83 | tar -x -C "$PRUEBA"
(
    cd "$PRUEBA" || exit 1
    hyperfine --warmup 3 --runs 30 'go test -count=1 ./...' "$HOME/go/bin/gotestsum -- -count=1 ./..."
    hyperfine --warmup 3 --runs 30 'go test -count=1 ./...' "$HOME/go/bin/ginkgo -r --no-color"
)
```

![Comparación con gotestsum](capturas/gotestsum.png)

![Comparación con Ginkgo CLI](capturas/ejecutores.png)

Después he quitado los permisos de escritura de la copia con `chmod -R a-w`. `go test` y gotestsum siguen ejecutando los tests. En cambio, `ginkgo -r --no-color` falla porque intenta guardar `turnos.test` dentro del paquete.

![Ejecución con los fuentes en solo lectura](capturas/solo-lectura.png)

Esto no significa que Ginkgo no pueda utilizarse con los fuentes en solo lectura: en las pruebas anteriores pude ejecutar un binario compilado fuera del directorio. Pero esa forma de ejecución necesitaba una preparación diferente y sus tiempos no son comparables con los de la suite actual.

![Ginkgo con el binario fuera de los fuentes (prueba anterior)](capturas/ginkgo-solo-lectura.png)

### Elección

Me quedo con `go test ./...` en Make. Tanto `go test` como gotestsum funcionan con los fuentes en solo lectura. En las treinta ejecuciones no hay una diferencia de tiempo clara entre los dos. Ambos permiten identificar los tests que fallan, aunque gotestsum añade un recuento final. Ginkgo también ejecuta los mismos tests, pero `ginkgo -r` intenta guardar el binario dentro del paquete. He comprobado que se puede ejecutar compilándolo fuera, aunque eso requiere un paso previo. Por eso mantengo `go test` para la tarea `make test`.

## Prueba de la HU001

En `internal/turnos/repartos_test.go`, el test `TestHU001RepartoDePales` comprueba dos situaciones:

- Hay tres trabajadores disponibles. Dos recogen palés y el tercero atiende caja. No quedan huecos obligatorios sin cubrir.
- Solo hay dos trabajadores disponibles. Los dos están recogiendo palés y no queda nadie que pueda atender caja.

En ambos casos la reposición queda sin cubrir porque puede aplazarse.

Para ejecutar este test:

```bash
go test -run '^TestHU001RepartoDePales$' -v ./...
```

## F.I.R.S.T.

- Fast: una de las ejecuciones de los tests del proyecto ha tardado 0,003 s según la salida de `go test`.
- Independent: cada caso de `TestAsignar` prepara sus propios huecos antes de hacer la asignación. He ejecutado los tests diez veces con `go test -shuffle=on -count=10 ./...` y han pasado todas.
- Repeatable: uso fechas fijas, como el 24 de noviembre de 2026, en lugar de obtener la fecha del sistema.
- Self-validating: uso las aserciones de Testify para comprobar los resultados y los errores. En `TestAsignar` también compruebo que una asignación rechazada no modifica el reparto y muestro los huecos esperados y los obtenidos si son distintos.
- Timely: los tests de los issues #25, #27, #28 y #29 se han escrito antes de implementar sus respectivas comprobaciones, como se puede ver en los commits.
