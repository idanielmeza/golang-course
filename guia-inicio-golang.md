# Guía de Inicio Rápido en Go

## ¿Qué es Go?

Go (también llamado Golang) es un lenguaje de programación creado por Google. Es como C# o Java, pero más simple y diseñado para hacer aplicaciones rápidas y que puedan hacer muchas cosas al mismo tiempo.

## Instalación

1. Ve a https://golang.org/dl/
2. Descarga el instalador para tu sistema operativo
3. Instálalo (siguiente, siguiente, finalizar)
4. Verifica que funcione abriendo una terminal y escribiendo:
```bash
go version
```

## Tu primer programa en Go

### 1. Crea una carpeta para tu proyecto
```bash
mkdir mi-primer-programa
cd mi-primer-programa
```

### 2. Inicializa el módulo (como package.json en Node.js)
```bash
go mod init mi-programa
```

### 3. Crea un archivo main.go
```go
package main

import "fmt"

func main() {
    fmt.Println("¡Hola mundo!")
}
```

### 4. Ejecuta el programa
```bash
go run main.go
```

## Conceptos Básicos Explicados

### Packages (Paquetes)
```go
package main  // Todo programa ejecutable empieza con package main
```
Es como los namespaces en C# o los packages en Java. Organizan el código.

### Imports (Importaciones)
```go
import "fmt"  // Para imprimir en pantalla
import "net/http"  // Para hacer servidores web
```
Como `using` en C# o `import` en Java.

### La función main
```go
func main() {
    // El código empieza aquí
}
```
Como `public static void main` en Java o `Main()` en C#.

## Variables y Tipos de Datos

### Declarar variables
```go
// Forma larga
var nombre string = "Juan"
var edad int = 25

// Forma corta (Go adivina el tipo)
nombre := "Juan"
edad := 25
```

### Tipos básicos
```go
// Textos
var texto string = "Hola"

// Números enteros
var numero int = 42
var numeroGrande int64 = 9999999999

// Números decimales
var precio float64 = 19.99

// Verdadero o falso
var activo bool = true

// Arrays (tamaño fijo)
var numeros [5]int = [5]int{1, 2, 3, 4, 5}

// Slices (como arrays pero pueden crecer)
var lista []string = []string{"manzana", "pera"}

// Maps (como diccionarios)
var persona map[string]string = map[string]string{
    "nombre": "Juan",
    "email": "juan@email.com",
}
```

## Funciones

### Función básica
```go
func saludar() {
    fmt.Println("¡Hola!")
}
```

### Función con parámetros
```go
func sumar(a int, b int) int {
    return a + b
}

// Uso
resultado := sumar(5, 3)  // resultado = 8
```

### Función que devuelve múltiples valores (único de Go)
```go
func dividir(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("no se puede dividir por cero")
    }
    return a / b, nil
}

// Uso
resultado, err := dividir(10, 2)
if err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Resultado:", resultado)
}
```

## Structs (como clases pero sin herencia)

```go
// Definir un struct
type Persona struct {
    Nombre string
    Edad   int
    Email  string
}

// Crear una persona
juan := Persona{
    Nombre: "Juan",
    Edad:   25,
    Email:  "juan@email.com",
}

// Acceder a los campos
fmt.Println(juan.Nombre)  // "Juan"
```

### Métodos (funciones de un struct)
```go
// Método para Persona
func (p Persona) Saludar() string {
    return "Hola, soy " + p.Nombre
}

// Uso
mensaje := juan.Saludar()  // "Hola, soy Juan"
```

## Punteros (referencias a memoria)

En Go, cuando pasas una variable a una función, se hace una copia. Los punteros te permiten pasar la referencia.

```go
// Sin puntero (no modifica el original)
func cambiarNombre(p Persona) {
    p.Nombre = "Pedro"  // Solo cambia la copia
}

// Con puntero (sí modifica el original)
func cambiarNombreReal(p *Persona) {
    p.Nombre = "Pedro"  // Cambia el original
}

// Uso
juan := Persona{Nombre: "Juan"}
cambiarNombre(juan)
fmt.Println(juan.Nombre)  // Sigue siendo "Juan"

cambiarNombreReal(&juan)  // & obtiene la dirección de memoria
fmt.Println(juan.Nombre)  // Ahora es "Pedro"
```

## Interfaces (contratos de comportamiento)

```go
// Una interfaz define qué métodos debe tener algo
type Hablador interface {
    Hablar() string
}

// Perro implementa Hablador
type Perro struct {
    Nombre string
}

func (p Perro) Hablar() string {
    return "Guau!"
}

// Gato también implementa Hablador
type Gato struct {
    Nombre string
}

func (g Gato) Hablar() string {
    return "Miau!"
}

// Función que acepta cualquier Hablador
func hacerHablar(h Hablador) {
    fmt.Println(h.Hablar())
}

// Uso
perro := Perro{Nombre: "Firulais"}
gato := Gato{Nombre: "Michi"}

hacerHablar(perro)  // "Guau!"
hacerHablar(gato)   // "Miau!"
```

## Control de flujo

### If-else
```go
edad := 18

if edad >= 18 {
    fmt.Println("Eres mayor de edad")
} else {
    fmt.Println("Eres menor de edad")
}
```

### For (el único bucle en Go)
```go
// Como for tradicional
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// Como while
contador := 0
for contador < 5 {
    fmt.Println(contador)
    contador++
}

// For infinito
for {
    // Se sale con break
    if algo {
        break
    }
}

// For each (range)
numeros := []int{1, 2, 3, 4, 5}
for indice, valor := range numeros {
    fmt.Printf("Índice: %d, Valor: %d\n", indice, valor)
}
```

### Switch
```go
dia := "lunes"

switch dia {
case "lunes", "martes", "miércoles", "jueves", "viernes":
    fmt.Println("Día laboral")
case "sábado", "domingo":
    fmt.Println("Fin de semana")
default:
    fmt.Println("Día inválido")
}
```

## Manejo de errores

Go no tiene try-catch. En su lugar, las funciones devuelven errores:

```go
func abrirArchivo(nombre string) (string, error) {
    if nombre == "" {
        return "", errors.New("el nombre no puede estar vacío")
    }
    // Simular lectura de archivo
    return "contenido del archivo", nil
}

// Uso
contenido, err := abrirArchivo("datos.txt")
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Println("Contenido:", contenido)
```

## Goroutines (hacer cosas en paralelo)

```go
// Función normal
func contar(nombre string) {
    for i := 1; i <= 5; i++ {
        fmt.Printf("%s: %d\n", nombre, i)
        time.Sleep(1 * time.Second)
    }
}

// Ejecutar en paralelo
func main() {
    // go hace que la función se ejecute en paralelo
    go contar("Goroutine 1")
    go contar("Goroutine 2")
    
    // Esperar para ver los resultados
    time.Sleep(6 * time.Second)
}
```

## Channels (comunicación entre goroutines)

```go
// Canal para enviar números
numeros := make(chan int)

// Goroutine que envía
go func() {
    numeros <- 42  // Enviar 42 al canal
}()

// Recibir del canal
valor := <-numeros
fmt.Println("Recibí:", valor)  // "Recibí: 42"
```

## Ejemplo práctico: API REST simple

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

type Usuario struct {
    ID     int    `json:"id"`
    Nombre string `json:"nombre"`
    Email  string `json:"email"`
}

var usuarios = []Usuario{
    {ID: 1, Nombre: "Juan", Email: "juan@email.com"},
    {ID: 2, Nombre: "María", Email: "maria@email.com"},
}

func obtenerUsuarios(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(usuarios)
}

func main() {
    // Definir ruta
    http.HandleFunc("/usuarios", obtenerUsuarios)
    
    // Iniciar servidor
    fmt.Println("Servidor corriendo en http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```

## Comandos útiles

```bash
# Ejecutar programa
go run main.go

# Compilar programa
go build main.go

# Instalar dependencias
go get github.com/gin-gonic/gin

# Limpiar dependencias
go mod tidy

# Ejecutar tests
go test

# Formatear código
go fmt
```

## Próximos pasos

1. **Practica los ejemplos**: Copia y modifica el código
2. **Haz proyectos pequeños**: Una calculadora, un todo list, etc.
3. **Lee código de otros**: GitHub tiene muchos proyectos en Go
4. **Usa el playground**: https://play.golang.org/ para probar código rápido

## Recursos recomendados

- Tour de Go (interactivo): https://tour.golang.org/
- Go by Example: https://gobyexample.com/
- Documentación oficial: https://golang.org/doc/