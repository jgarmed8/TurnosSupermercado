# Elección de la imagen base

Necesito una imagen para pasar los tests del reparto con `make test` sin tener que instalar Go y Make en cada equipo.

## Criterios de búsqueda

Buscaré imágenes en Docker Hub, GitHub Container Registry y Quay:

- Imágenes de Go y sus variantes.
- Distribuciones Linux sobre las que pueda instalar Go.
- Imágenes de terceros, buscando `golang` y `go`.

Para las imágenes de terceros consultaré los primeros diez resultados de cada búsqueda ordenados por relevancia, cuando el registro permita hacerlo.

Consultaré la documentación de cada imagen y las etiquetas disponibles. Buscaré también el repositorio desde el que se construye para comprobar qué lleva instalado.

## Criterios de aceptación

Descartaré las imágenes que no cumplan todas estas condiciones:

- Se puede consultar cómo se construye la imagen base.
- Se utiliza la última versión disponible de la imagen base.
- Permiten pasar los tests con la última versión estable de Go sin fijar una versión concreta en el Dockerfile.

No descartaré una imagen por no traer Go o Make, ya que puedo instalarlos al construirla.

## Criterio de elección

La imagen se construye pocas veces, pero hay que descargarla para pasar los tests en equipos que no la tienen.

Compararé el tamaño comprimido de las imágenes finales, con todo lo necesario para pasar los tests instalado, y elegiré la que menos ocupe.

## Pruebas

Para cada candidata prepararé una imagen que contenga Go, Make y las dependencias del proyecto, sin añadir herramientas que no necesite.

Comprobaré que `make test` funciona con el usuario sin privilegios de la imagen y también con el UID 1001, montando los fuentes en solo lectura y sin conexión a la red.

Construiré las imágenes y realizaré las pruebas mediante GitHub Actions en máquinas con arquitectura x86_64.

Publicaré cada candidata en Docker Hub con una etiqueta distinta y consultaré su tamaño comprimido para la misma arquitectura.

La última versión estable de Go consultada el 17 de diciembre de 2026 es la 1.27.5.
