package storage

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type MemoryStorage[T Entity] struct {
	data    map[string]T
	mu      sync.RWMutex
	counter int
}

func NewMemoryStorage[T Entity]() *MemoryStorage[T] {
	return &MemoryStorage[T]{
		data: make(map[string]T),
	}
}

func (s *MemoryStorage[T]) generateID() string {
	s.counter++
	return fmt.Sprintf("%d-%d", time.Now().Unix(), s.counter)
}

func (s *MemoryStorage[T]) Save(item T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Validar si el item implementa Validator
	if validator, ok := any(item).(Validator); ok {
		if err := validator.Validate(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}
	
	// Generar ID si es necesario
	if idGetter, ok := any(item).(interface{ GetID() string }); ok {
		if id := idGetter.GetID(); id == "" {
			item.SetID(s.generateID())
		}
	} else {
		item.SetID(s.generateID())
	}
	
	item.UpdateTimestamps()
	
	// Obtener el ID para usar como clave
	var id string
	if idGetter, ok := any(item).(interface{ GetID() string }); ok {
		id = idGetter.GetID()
	} else {
		// Usar reflexión como último recurso
		id = s.generateID()
		item.SetID(id)
	}
	
	s.data[id] = item
	return nil
}

func (s *MemoryStorage[T]) FindByID(id string) (T, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	item, exists := s.data[id]
	if !exists {
		var zero T
		return zero, errors.New("item not found")
	}
	
	return item, nil
}

func (s *MemoryStorage[T]) FindAll() []T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	items := make([]T, 0, len(s.data))
	for _, item := range s.data {
		items = append(items, item)
	}
	
	return items
}

func (s *MemoryStorage[T]) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if _, exists := s.data[id]; !exists {
		return errors.New("item not found")
	}
	
	delete(s.data, id)
	return nil
}

func (s *MemoryStorage[T]) Update(id string, item T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if _, exists := s.data[id]; !exists {
		return errors.New("item not found")
	}
	
	// Validar si el item implementa Validator
	if validator, ok := any(item).(Validator); ok {
		if err := validator.Validate(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}
	
	item.SetID(id)
	item.UpdateTimestamps()
	s.data[id] = item
	
	return nil
}

// Método adicional para obtener items con filtrado
func (s *MemoryStorage[T]) FindWhere(predicate func(T) bool) []T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var results []T
	for _, item := range s.data {
		if predicate(item) {
			results = append(results, item)
		}
	}
	
	return results
}

// Método para contar elementos
func (s *MemoryStorage[T]) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return len(s.data)
}

// Método para limpiar el storage
func (s *MemoryStorage[T]) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.data = make(map[string]T)
	s.counter = 0
}