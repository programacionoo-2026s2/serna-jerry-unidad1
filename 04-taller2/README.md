# 04-taller2: Calculadora de línea de comandos

## Descripción

Calculadora desarrollada en Go que permite sumar, restar, multiplicar y dividir dos números desde la terminal. Utiliza switch para seleccionar la operación y valida los argumentos, los operandos y la división por cero.

## Cómo ejecutar

Compilar:
    go build -o calc.exe .

Ejecutar:
    .\calc.exe 12.5 x 4

Códigos de salida:
- 0: operación exitosa.
- 1: operandos inválidos, operador no soportado o división por cero.
- 2: cantidad incorrecta de argumentos.

## Pruebas realizadas

| Comando | Resultado obtenido | Código |
|---|---|---|
| calc 12.5 x 4 | 12.5 x 4 = 50 | 0 |
| calc 7 - 10 | 7 - 10 = -3 | 0 |
| calc 9 / 2 | 9 / 2 = 4.5 | 0 |
| calc 2 "*" 3 | 2 * 3 = 6 | 0 |
| calc 9 / 0 | error: división por cero | 1 |
| calc 3 % 2 | operador no soportado: "%" | 1 |
| calc a + 1 | los operandos deben ser números | 1 |
| calc 5 + | Línea de uso | 2 |

Las ocho pruebas coincidieron con los resultados esperados.

## Preguntas

### a) ¿Por qué conviene aceptar x además de * como operador?

Porque algunas terminales, como Bash, interpretan el asterisco sin comillas como un patrón de nombres de archivos. En mi código utilicé case "x", "*" para aceptar ambos operadores. En PowerShell ejecuté el asterisco entre comillas y obtuve correctamente el resultado 6.

### b) ¿Por qué se comprueba b == 0 antes de dividir?

Para evitar una división por cero. En mi código utilizo if b == 0 para mostrar un mensaje de error y terminar con os.Exit(1). Si eliminara esta comprobación y ejecutara calc 9 / 0, el resultado sería +Inf porque los operandos son float64.
