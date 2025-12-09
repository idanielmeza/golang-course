package main

import (
	"encoding/json"
	"fmt"
	"log"
	"taskmanager/models"
	"taskmanager/storage"
	"taskmanager/utils"
)

func main() {
	// Inicializar storages
	userStorage := storage.NewMemoryStorage[*models.User]()
	taskStorage := storage.NewMemoryStorage[*models.Task]()
	projectStorage := storage.NewMemoryStorage[*models.Project]()
	
	// Demostrar manejo de errores con defer/recover
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered from panic: %v", r)
		}
	}()
	
	// Crear usuarios
	fmt.Println("=== Creando Usuarios ===")
	users := []*models.User{
		{Name: "John Doe", Email: "john@example.com"},
		{Name: "Jane Smith", Email: "jane@example.com"},
		{Name: "Bob Wilson", Email: "bob@example.com"},
	}
	
	for _, user := range users {
		if err := userStorage.Save(user); err != nil {
			log.Printf("Error guardando usuario: %v", err)
		} else {
			fmt.Printf("Usuario creado: %s (ID: %s)\n", user.Name, user.ID)
		}
	}
	
	// Crear proyecto
	fmt.Println("\n=== Creando Proyecto ===")
	project := &models.Project{
		Name:        "Sistema de Gestión",
		Description: "Proyecto para gestionar tareas del equipo",
		OwnerID:     users[0].ID,
		Owner:       users[0],
	}
	
	if err := projectStorage.Save(project); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Proyecto creado: %s (ID: %s)\n", project.Name, project.ID)
	
	// Crear tareas
	fmt.Println("\n=== Creando Tareas ===")
	tasks := []*models.Task{
		{
			Title:       "Implementar autenticación",
			Description: "Sistema de login con JWT",
			Status:      models.StatusPending,
			Priority:    models.PriorityHigh,
			AssigneeID:  users[0].ID,
		},
		{
			Title:       "Crear API REST",
			Description: "Endpoints para CRUD de usuarios",
			Status:      models.StatusInProgress,
			Priority:    models.PriorityHigh,
			AssigneeID:  users[1].ID,
		},
		{
			Title:       "Documentar API",
			Description: "Swagger/OpenAPI documentation",
			Status:      models.StatusPending,
			Priority:    models.PriorityMedium,
			AssigneeID:  users[2].ID,
		},
		{
			Title:       "Configurar CI/CD",
			Description: "Pipeline con GitHub Actions",
			Status:      models.StatusCompleted,
			Priority:    models.PriorityMedium,
			AssigneeID:  users[0].ID,
		},
		{
			Title:       "Optimizar queries",
			Description: "Mejorar performance de base de datos",
			Status:      models.StatusPending,
			Priority:    models.PriorityLow,
			AssigneeID:  users[1].ID,
		},
	}
	
	for _, task := range tasks {
		if err := taskStorage.Save(task); err != nil {
			log.Printf("Error guardando tarea: %v", err)
		} else {
			fmt.Printf("Tarea creada: %s (ID: %s, Status: %s)\n", task.Title, task.ID, task.Status)
			// Agregar al proyecto
			if err := project.AddTask(task); err != nil {
				log.Printf("Error agregando tarea al proyecto: %v", err)
			}
		}
	}
	
	// Actualizar proyecto en storage
	if err := projectStorage.Update(project.ID, project); err != nil {
		log.Printf("Error actualizando proyecto: %v", err)
	}
	
	// Demostrar filtros genéricos
	fmt.Println("\n=== Usando Filtros Genéricos ===")
	
	// Filtrar tareas pendientes
	allTasks := taskStorage.FindAll()
	pendingTasks := utils.Filter(allTasks, func(t *models.Task) bool {
		return t.Status == models.StatusPending
	})
	fmt.Printf("Tareas pendientes: %d\n", len(pendingTasks))
	for _, task := range pendingTasks {
		fmt.Printf("  - %s (Prioridad: %d)\n", task.Title, task.Priority)
	}
	
	// Filtrar tareas de alta prioridad
	highPriorityTasks := utils.Filter(allTasks, func(t *models.Task) bool {
		return t.Priority == models.PriorityHigh
	})
	fmt.Printf("\nTareas de alta prioridad: %d\n", len(highPriorityTasks))
	for _, task := range highPriorityTasks {
		fmt.Printf("  - %s (Status: %s)\n", task.Title, task.Status)
	}
	
	// Usar Map para obtener títulos
	taskTitles := utils.Map(allTasks, func(t *models.Task) string {
		return t.Title
	})
	fmt.Printf("\nTodos los títulos: %v\n", taskTitles)
	
	// Agrupar tareas por status
	tasksByStatus := utils.GroupBy(allTasks, func(t *models.Task) models.TaskStatus {
		return t.Status
	})
	fmt.Println("\nTareas agrupadas por status:")
	for status, tasks := range tasksByStatus {
		fmt.Printf("  %s: %d tareas\n", status, len(tasks))
	}
	
	// Verificar si hay tareas críticas sin asignar
	hasCriticalUnassigned := utils.Any(allTasks, func(t *models.Task) bool {
		return t.Priority == models.PriorityHigh && t.AssigneeID == ""
	})
	fmt.Printf("\n¿Hay tareas críticas sin asignar? %v\n", hasCriticalUnassigned)
	
	// Demostrar métodos del proyecto
	fmt.Println("\n=== Métodos del Proyecto ===")
	fmt.Printf("Tasa de completación del proyecto: %.2f%%\n", project.CompletionRate())
	
	completedTasks := project.GetTasksByStatus(models.StatusCompleted)
	fmt.Printf("Tareas completadas en el proyecto: %d\n", len(completedTasks))
	
	// Exportar proyecto a JSON
	jsonData, err := project.ExportToJSON()
	if err != nil {
		log.Printf("Error exportando a JSON: %v", err)
	} else {
		fmt.Println("\n=== Proyecto en JSON ===")
		var prettyJSON map[string]interface{}
		json.Unmarshal(jsonData, &prettyJSON)
		// Mostrar solo resumen
		fmt.Printf("Nombre: %v\n", prettyJSON["Name"])
		fmt.Printf("Número de tareas: %d\n", len(project.Tasks))
	}
	
	// Demostrar actualización de tareas
	fmt.Println("\n=== Actualizando Tareas ===")
	if len(pendingTasks) > 0 {
		taskToStart := pendingTasks[0]
		if err := taskToStart.Start(); err != nil {
			log.Printf("Error iniciando tarea: %v", err)
		} else {
			if err := taskStorage.Update(taskToStart.ID, taskToStart); err != nil {
				log.Printf("Error actualizando tarea: %v", err)
			} else {
				fmt.Printf("Tarea '%s' iniciada\n", taskToStart.Title)
			}
		}
	}
	
	// Demostrar validación
	fmt.Println("\n=== Demostración de Validación ===")
	invalidUser := &models.User{
		Name:  "A", // Muy corto
		Email: "invalid-email", // Email inválido
	}
	
	if err := userStorage.Save(invalidUser); err != nil {
		fmt.Printf("Error esperado al guardar usuario inválido: %v\n", err)
	}
	
	invalidTask := &models.Task{
		Title:    "", // Título vacío
		Priority: 10, // Prioridad inválida
	}
	
	if err := taskStorage.Save(invalidTask); err != nil {
		fmt.Printf("Error esperado al guardar tarea inválida: %v\n", err)
	}
	
	// Estadísticas finales
	fmt.Println("\n=== Estadísticas Finales ===")
	fmt.Printf("Total de usuarios: %d\n", userStorage.Count())
	fmt.Printf("Total de tareas: %d\n", taskStorage.Count())
	fmt.Printf("Total de proyectos: %d\n", projectStorage.Count())
	
	// Partition de tareas (completadas vs no completadas)
	completed, notCompleted := utils.Partition(allTasks, func(t *models.Task) bool {
		return t.Status == models.StatusCompleted
	})
	fmt.Printf("Tareas completadas: %d, No completadas: %d\n", len(completed), len(notCompleted))
}