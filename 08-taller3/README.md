# 08-taller3: Tienda con Agregar y Buscar

## Descripción
Programa en Go que permite agregar productos a una tienda, buscarlos por código y modificar su stock mediante punteros.

## Cómo ejecutar
go run .

## Pruebas realizadas
Salida esperada:

    2
    <nil> 10
    10
    true

## Preguntas

### 1. De UML a Go
Se agregó un puntero (*Producto) para acceder al producto original y un error para informar cuando el código buscado no existe.

### 2. Puntero al elemento
El stock cambió porque p apunta al producto original del slice. Si utilizara for _, p := range y devolviera &p, modificaría una copia y el stock original seguiría en 15.

### 3. Valor o puntero
Agregar utiliza un receptor *Tienda porque necesita modificar el slice Productos de la tienda original al incorporar nuevos productos con append.
