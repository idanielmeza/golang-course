# Ejercicio: Sistema de Gestión de Tareas

## Objetivo
Crear un sistema de gestión de tareas que demuestre el uso de structs, interfaces, generics, y punteros.

## Requisitos

1. **Definir las estructuras:**
   - `Task`: con campos ID, Title, Description, Status, Priority, CreatedAt, UpdatedAt
   - `User`: con campos ID, Name, Email
   - `Project`: con campos ID, Name, Tasks (slice de Task), Owner (User)

2. **Implementar interfaces:**
   - `Storage[T]`: interfaz genérica con métodos Save, FindByID, FindAll, Delete
   - `Validator`: interfaz con método Validate() error

3. **Crear implementaciones:**
   - `MemoryStorage[T]`: implementación en memoria de Storage
   - Implementar Validator para Task, User y Project

4. **Funcionalidades requeridas:**
   - CRUD de tareas, usuarios y proyectos
   - Filtrar tareas por status o prioridad (usar generics)
   - Asignar tareas a proyectos
   - Validación de datos antes de guardar
   - Manejo de errores apropiado

5. **Requisitos técnicos:**
   - Usar punteros donde sea apropiado
   - Implementar al menos una función genérica para filtrado
   - Usar embedding para reutilizar código
   - Implementar manejo de errores con defer/recover donde sea necesario

## Estructura sugerida

```
ejercicio/
├── main.go
├── models/
│   ├── task.go
│   ├── user.go
│   └── project.go
├── storage/
│   ├── interface.go
│   └── memory.go
└── utils/
    └── filters.go
```

## Ejemplo de uso esperado

```go
func main() {
    // Crear storage
    taskStorage := NewMemoryStorage[*Task]()
    userStorage := NewMemoryStorage[*User]()
    
    // Crear usuario
    user := &User{Name: "John Doe", Email: "john@example.com"}
    userStorage.Save(user)
    
    // Crear tareas
    task1 := &Task{
        Title:    "Implementar login",
        Status:   "pending",
        Priority: 5,
    }
    
    // Validar antes de guardar
    if err := task1.Validate(); err != nil {
        log.Fatal(err)
    }
    
    taskStorage.Save(task1)
    
    // Filtrar tareas
    pendingTasks := Filter(taskStorage.FindAll(), func(t *Task) bool {
        return t.Status == "pending"
    })
}
```

## Puntos extra
- Implementar un método para exportar proyectos a JSON
- Agregar concurrencia segura al MemoryStorage usando mutex
- Implementar un sistema de notificaciones usando channels