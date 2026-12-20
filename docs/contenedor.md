# Elección de la imagen base

Necesito una imagen para pasar los tests del reparto con `make test` sin tener que instalar Go y Make en cada equipo.

## Criterios de búsqueda

Buscaré imágenes en Docker Hub, GitHub Container Registry y Quay:

- Imágenes de Go y sus variantes.
- Distribuciones Linux sobre las que pueda instalar Go.
- Imágenes de terceros, buscando `golang` y `go`.

Para las imágenes de terceros consultaré los primeros diez resultados de cada búsqueda ordenados por relevancia, cuando el registro permita hacerlo.

Consultaré la documentación de cada imagen, sus etiquetas y el repositorio desde el que se construye.

## Criterios de aceptación

Descartaré las imágenes que no cumplan todas estas condiciones:

- Se puede consultar cómo se construye la imagen base.
- Se utiliza la última versión disponible de la imagen base.
- Permiten pasar los tests con la última versión estable de Go sin fijar una versión concreta en el Dockerfile.

No descartaré una imagen por no traer Go o Make, ya que puedo instalarlos al construirla.

## Criterio de elección

La imagen se construye pocas veces, pero hay que descargarla para pasar los tests en equipos que no la tienen.

Compararé el tamaño comprimido de las imágenes finales, con todo lo necesario para pasar los tests instalado, y elegiré la que menos ocupe.

## Imágenes encontradas

La búsqueda se ha realizado los días 17 y 20 de diciembre de 2026. La última versión estable de Go en esas fechas era la [1.27.5](https://go.dev/dl/).

### Imágenes de Go

La [imagen oficial de Go](https://hub.docker.com/_/golang) tiene variantes sobre Debian y Alpine. Su construcción se puede consultar en [docker-library/golang](https://github.com/docker-library/golang).

- `golang:latest`
- `golang:alpine`

### Distribuciones Linux

- [alpine:latest](https://hub.docker.com/_/alpine)
- [debian:stable-slim](https://hub.docker.com/_/debian)
- [ubuntu:latest](https://hub.docker.com/_/ubuntu)
- [fedora:latest](https://hub.docker.com/_/fedora)
- [photon:latest](https://hub.docker.com/_/photon)

En Alpine instalo Go mediante `apk`. En las demás distribuciones descargo Go desde su página oficial.

### Imágenes de terceros

- [jitesoft/go:latest](https://hub.docker.com/r/jitesoft/go), cuya construcción se puede consultar en [GitLab](https://gitlab.com/jitesoft/dockerfiles/go).
- [quay.io/prometheus/golang-builder:latest](https://quay.io/repository/prometheus/golang-builder), cuyo repositorio está en [GitHub](https://github.com/prometheus/golang-builder).

No he construido el entorno de pruebas sobre [alpinelinux/golang:latest](https://hub.docker.com/r/alpinelinux/golang/tags) ni [openeuler/go:latest](https://hub.docker.com/r/openeuler/go/tags) porque sus imágenes base ocupan 152,87 MB y 269,48 MB respectivamente, más que la imagen final obtenida con `golang:alpine`.

## Pruebas y mediciones

He construido y probado las nueve imágenes mediante el [workflow de medición](https://github.com/jgarmed8/TurnosSupermercado/blob/6fe3963/.github/workflows/medir.yml) de la rama `medir-imagenes`.

Todas utilizan Go 1.27.5 y pasan los tests con el usuario predeterminado y con el UID 1001, sin conexión a la red y con los fuentes montados en solo lectura.

Los resultados se pueden consultar en [esta ejecución de GitHub Actions](https://github.com/jgarmed8/TurnosSupermercado/actions/runs/50637203497).

He consultado el tamaño comprimido de las imágenes finales en [Docker Hub](https://hub.docker.com/r/jgarmed8/turnossupermercado/tags) para `linux/amd64`.

También he medido cuánto tarda cada imagen en pasar los tests en mi portátil. Para ello he descargado las imágenes de la ejecución anterior y he utilizado Hyperfine 1.18.0:

```bash
hyperfine --warmup 3 --runs 10 \
  --parameter-list imagen golang,golang-alpine,alpine,debian,jitesoft,prometheus,ubuntu,fedora,photon \
  --export-markdown /tmp/turnos-tiempos.md \
  'docker run --rm --pull=never -u 1001 --network none -v "$PWD":/app/test:ro jgarmed8/turnossupermercado:medir-{imagen}-50637203497'
```

Hago tres ejecuciones de calentamiento y diez mediciones por imagen. No incluyo el tiempo de descarga y en cada ejecución se crea un contenedor nuevo.

Resultados del 20 de diciembre de 2026:

| Imagen base | Commit | Tamaño comprimido | Tiempo medio ± desviación |
|---|---|---:|---:|
| `golang:alpine` | [d034560](https://github.com/jgarmed8/TurnosSupermercado/commit/d034560) | 72,06 MB | 4,732 ± 0,286 s |
| `jitesoft/go:latest` | [630199f](https://github.com/jgarmed8/TurnosSupermercado/commit/630199f) | 86,17 MB | 5,183 ± 0,693 s |
| `photon:latest` | [b14bb37](https://github.com/jgarmed8/TurnosSupermercado/commit/b14bb37) | 100,31 MB | 5,116 ± 0,132 s |
| `debian:stable-slim` | [d034560](https://github.com/jgarmed8/TurnosSupermercado/commit/d034560) | 102,65 MB | 6,189 ± 2,060 s |
| `ubuntu:latest` | [2d1e809](https://github.com/jgarmed8/TurnosSupermercado/commit/2d1e809) | 117,35 MB | 5,668 ± 1,179 s |
| `alpine:latest` | [d034560](https://github.com/jgarmed8/TurnosSupermercado/commit/d034560) | 131,23 MB | 8,026 ± 1,641 s |
| `fedora:latest` | [f7691d5](https://github.com/jgarmed8/TurnosSupermercado/commit/f7691d5) | 139,11 MB | 5,086 ± 0,177 s |
| `golang:latest` | [d034560](https://github.com/jgarmed8/TurnosSupermercado/commit/d034560) | 302,37 MB | 4,632 ± 0,049 s |
| `quay.io/prometheus/golang-builder:latest` | [d9e1f9e](https://github.com/jgarmed8/TurnosSupermercado/commit/d9e1f9e) | 1,72 GB | 8,217 ± 1,051 s |

Algunas imágenes presentan bastante variación entre ejecuciones, especialmente Debian y Alpine.

## Elección

Elijo `golang:alpine` porque es la imagen final que menos ocupa. Incluye la última versión estable de Go y solo necesito instalar Make.

Aunque `golang:latest` tarda 0,1 segundos menos de media, ocupa unos 230 MB más. No me compensa descargar una imagen mayor por esa diferencia de tiempo.

## Contenedor de pruebas

Copio `go.mod` y el `Makefile` para ejecutar `make install` durante la construcción de la imagen, aunque actualmente el proyecto no tiene dependencias externas. Después los borro porque los tests utilizan los archivos montados en `/app/test`.

Los tests se ejecutan con el usuario sin privilegios `tester`. Los fuentes se montan en `/app/test` y utilizo `/tmp/go-cache` para `GOCACHE` y `/tmp/go-mod` para `GOMODCACHE`, evitando escribir en los fuentes.

El contenedor ejecuta `make test` al arrancar.

He comprobado el contenido de la imagen abriendo un shell en el contenedor.

![Inspección del contenedor](../img/inspeccion-contenedor.png)

## Publicación

La imagen se publica en Docker Hub mediante `.github/workflows/contenedor.yml` cuando cambia el Dockerfile, el Makefile, `go.mod`, `go.sum`, el README o el propio workflow en las ramas `Objetivo-5` y `main`.

El workflow también actualiza la descripción de Docker Hub con el contenido del README.

Si solo cambia el código Go no hace falta reconstruir la imagen, ya que los fuentes se montan al ejecutar el contenedor.

También se ha configurado una reconstrucción semanal para utilizar las nuevas versiones de Go cuando el workflow esté en la rama principal.

He comprobado que la imagen descargada de Docker Hub pasa los tests con el UID 1001 y los fuentes en solo lectura.
