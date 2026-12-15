# 07-taller1: Structs, punteros y anidación

## Descripción

Programa en Go que representa los libros de una librería mediante los structs Autor y Libro. Permite modificar campos y comparar el paso por copia y por puntero.

## Cómo ejecutar

Ejecutar: go run .

Las dos primeras líneas muestran los libros creados.
La tercera muestra el precio modificado del primer libro.
La cuarta y quinta muestran los descuentos por copia y puntero.
Las últimas dos muestran los títulos y sus autores.

## Pruebas realizadas

```text
{Titulo:Cuentos de la luna Paginas:180 Precio:12.5 Autor:{Nombre: Pais:}}
{Titulo:Atlas del mar Paginas:320 Precio:25 Autor:{Nombre:Rosa Vega Pais:Peru}}
Cuentos de la luna 10
copia: 25
puntero: 20
Cuentos de la luna de Ana Mora (Chile)
Atlas del mar de Rosa Vega (Peru)
```

Las siete líneas coinciden con la salida esperada.

## Preguntas

### a) ¿Por qué el precio sigue en 25 al pasar por copia y baja a 20 al pasar por puntero?

Porque aplicarDescuentoCopia(l2, 20) modifica una copia del libro sin afectar al original. En cambio, aplicarDescuento(&l2, 20) recibe la dirección del libro original y modifica su precio aplicando el descuento del 20%.

### b) ¿Qué mensaje da Go al llamar a aplicarDescuento sin el &?

El error obtenido fue:

cannot use l2 (variable of struct type Libro) as *Libro value in argument to aplicarDescuento

Esto significa que la función espera un puntero de tipo *Libro y no un valor de tipo Libro. Para corregirlo, volví a colocar el símbolo & antes de l2.