# Herramientas para los tests

Necesito comprobar que Juan puede repartir las tareas entre los trabajadores teniendo en cuenta sus horarios, las tareas que pueden hacer y las que ya tienen asignadas.

He buscado alternativas en la [documentación de Go](https://pkg.go.dev/testing) y en el apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

Para hacer las pruebas he usado una copia del código en un directorio temporal. Así no añado al proyecto las dependencias de todas las herramientas que estoy comparando.

Las medidas se han hecho en Linux con Go 1.27.4 y Hyperfine 1.18.0, con tres ejecuciones de calentamiento y treinta mediciones. He usado `go test -count=1` para que se ejecuten los tests cada vez.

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

- Que termine después de ejecutar los tests.
- Que funcione con los fuentes en solo lectura.
- Tiempo que tarda en ejecutar los mismos tests.

### Opciones

- [go test](https://pkg.go.dev/cmd/go): busca, compila y ejecuta los tests de los paquetes.
- [Ginkgo CLI](https://onsi.github.io/ginkgo/) (2.34.0).
- [GoConvey CLI](https://github.com/smartystreets/goconvey): inicia un servidor para consultar los resultados desde el navegador. No lo he medido porque necesito que la tarea `test` termine por sí sola.
- [gotestsum](https://github.com/gotestyourself/gotestsum) (1.13.0): ejecuta los tests con `go test` y muestra un resumen de los resultados.

### Pruebas

Primero he ejecutado los dos casos escritos con Ginkgo usando las dos órdenes:

- `go test -count=1`: 502,5 ± 10,8 ms.
- Ginkgo CLI: 609,9 ± 7,1 ms.

![Comparación de ejecutores](capturas/ejecutores.png)

Después he quitado los permisos de escritura del directorio temporal con `chmod -R a-w`.

Con `go test` pasan los tests. Ginkgo falla porque intenta guardar el fichero `marco_ginkgo.test` dentro del directorio del paquete.

![Ejecutores con los fuentes en solo lectura](capturas/solo-lectura.png)

También he probado a ejecutar los tests escritos con `testing` indicando otro directorio para el binario mediante `-o`. Ginkgo no reconoce esta opción al ejecutar los tests, mientras que con `go test` pasan sin necesidad de cambiar ningún permiso.

![Prueba de Ginkgo con la opción -o](capturas/ginkgo-opcion-o.png)

He probado a compilar el binario con `go test -c -o` indicando un directorio fuera de los fuentes. Al ejecutar ese binario con Ginkgo pasan los dos casos.

![Ginkgo con el binario fuera de los fuentes](capturas/ginkgo-solo-lectura.png)

He vuelto a medir los tiempos incluyendo la compilación del binario en cada ejecución:

- `go test`: 502,6 ± 8,9 ms.
- Compilación externa y ejecución con Ginkgo: 334,6 ± 8,6 ms.

![Comparación con los fuentes en solo lectura](capturas/ejecutores-solo-lectura.png)

Con el binario fuera de los fuentes, Ginkgo tarda menos. He intentado hacer lo mismo con el binario de los tests escritos únicamente con `testing`, pero falla porque no reconoce la opción `-ginkgo.seed`.

También he comparado `go test` con gotestsum usando todos los tests del proyecto que tenía en ese momento y manteniendo los fuentes en solo lectura. Con las dos órdenes pasan los tests y obtengo un código de salida 0.

Para repetir esta prueba, utilizo el código que tenía cuando guardé la captura (`14e8697`):

```bash
PRUEBA=$(mktemp -d)
mkdir -p "$PRUEBA/proyecto" "$PRUEBA/bin"

git archive 14e8697 | tar -x -C "$PRUEBA/proyecto"

GOBIN="$PRUEBA/bin" go install gotest.tools/gotestsum@v1.13.0

chmod -R a-w "$PRUEBA/proyecto"

(
    cd "$PRUEBA/proyecto"
    hyperfine --warmup 3 --runs 30 'go test -count=1 ./...' "$PRUEBA/bin/gotestsum -- -count=1 ./..."
)
```

La comparación se ejecuta sin permisos de administrador.

- `go test -count=1 ./...`: 268,6 ± 7,4 ms.
- `gotestsum -- -count=1 ./...`: 273,2 ± 8,6 ms.

![Comparación con gotestsum](capturas/gotestsum.png)

La diferencia entre las dos órdenes es de 4,6 ms. Es pequeña respecto a la variación de los tiempos medidos, por lo que no voy a decidir únicamente por el tiempo.

### Elección

Voy a usar `go test ./...` desde Make. Funciona con los fuentes en solo lectura sin tener que configurar otro directorio. Ginkgo ha sido más rápido al ejecutar su propio binario con la compilación externa, pero esa misma forma de ejecución no ha funcionado con los tests escritos únicamente con `testing`.

Con gotestsum tampoco encuentro una diferencia clara de tiempo respecto a `go test`. Su resumen muestra el número de tests ejecutados, pero para comprobar el reparto me basta con la salida de `go test`, que también me permite identificar los casos que fallan con `-v`.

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
