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

La búsqueda se ha realizado el 17 de diciembre de 2026. La última versión estable de Go en esa fecha es la [1.27.5](https://go.dev/dl/).

### Imágenes de Go

La [imagen oficial de Go](https://hub.docker.com/_/golang) tiene variantes sobre Debian y Alpine. Su construcción se puede consultar en [docker-library/golang](https://github.com/docker-library/golang).

- `golang:latest`: incluye Go y Make.
- `golang:alpine`: incluye Go, pero necesito instalar Make.

### Distribuciones Linux

He preparado imágenes sobre Debian y Alpine para comparar la instalación de Go sobre estas distribuciones con las imágenes oficiales de Go.

- `alpine:latest`: instalo Go y Make mediante `apk`.
- `debian:stable-slim`: instalo Make mediante `apt` y descargo Go desde su página oficial, porque la versión disponible en los repositorios de Debian es anterior a la última estable.

También he consultado Ubuntu, Fedora y Photon, aunque no las he incluido en las mediciones.

### Imágenes de terceros

He consultado los resultados de Docker Hub, GitHub Container Registry y Quay. Al ejecutar algunas de las imágenes encontradas he obtenido los siguientes resultados:

- `alpinelinux/golang:latest`, `openeuler/go:latest` y `jitesoft/go:latest`: incluyen Go 1.27.5, pero no Make.
- `quay.io/prometheus/golang-builder:latest`: incluye Go 1.27.5 y Make.
- `lehighlts/go:latest`: incluye Go 1.26.6.
- `cleanstart/go:latest-dev`: no se encuentra el comando `go`.
- `quay.io/projectquay/golang:latest`: no he encontrado la etiqueta `latest`.

Las mediciones realizadas hasta ahora corresponden a las cuatro imágenes de Go, Debian y Alpine.

## Pruebas y mediciones

He preparado un Dockerfile para cada imagen en el [commit d034560](https://github.com/jgarmed8/TurnosSupermercado/commit/d034560).

Las imágenes se han construido y probado mediante el [workflow de medición](https://github.com/jgarmed8/TurnosSupermercado/blob/medir-imagenes/.github/workflows/medir.yml) del [commit c995df2](https://github.com/jgarmed8/TurnosSupermercado/commit/c995df2).

Los resultados se pueden consultar en [esta ejecución de GitHub Actions](https://github.com/jgarmed8/TurnosSupermercado/actions/runs/50019777692).

Las cuatro utilizan Go 1.27.5 y pasan los tests con el usuario predeterminado y con el UID 1001, sin conexión a la red y con los fuentes montados en solo lectura.

He publicado las imágenes en [Docker Hub](https://hub.docker.com/r/jgarmed8/turnossupermercado/tags) para consultar su tamaño comprimido con todo lo necesario para pasar los tests instalado.

Los tamaños obtenidos el 17 de diciembre de 2026 para `linux/amd64` son:

- `golang:alpine`: 72,06 MB.
- `debian:stable-slim`: 105,40 MB.
- `alpine:latest`: 131,23 MB.
- `golang:latest`: 308,38 MB.

## Elección

De las cuatro imágenes medidas, elijo `golang:alpine`, que es la que menos ocupa. Incluye la última versión estable de Go y solo necesito instalar Make.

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
