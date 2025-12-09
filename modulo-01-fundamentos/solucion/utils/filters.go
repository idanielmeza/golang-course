package utils

// Filter es una función genérica para filtrar slices
func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, item := range slice {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Map transforma elementos de un slice a otro tipo
func Map[T any, R any](slice []T, transform func(T) R) []R {
	result := make([]R, len(slice))
	for i, item := range slice {
		result[i] = transform(item)
	}
	return result
}

// Reduce aplica una función acumuladora sobre un slice
func Reduce[T any, R any](slice []T, initial R, reducer func(R, T) R) R {
	result := initial
	for _, item := range slice {
		result = reducer(result, item)
	}
	return result
}

// Find busca el primer elemento que cumple con el predicado
func Find[T any](slice []T, predicate func(T) bool) (T, bool) {
	for _, item := range slice {
		if predicate(item) {
			return item, true
		}
	}
	var zero T
	return zero, false
}

// Any verifica si algún elemento cumple con el predicado
func Any[T any](slice []T, predicate func(T) bool) bool {
	for _, item := range slice {
		if predicate(item) {
			return true
		}
	}
	return false
}

// All verifica si todos los elementos cumplen con el predicado
func All[T any](slice []T, predicate func(T) bool) bool {
	for _, item := range slice {
		if !predicate(item) {
			return false
		}
	}
	return true
}

// GroupBy agrupa elementos por una clave
func GroupBy[T any, K comparable](slice []T, keyFunc func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, item := range slice {
		key := keyFunc(item)
		result[key] = append(result[key], item)
	}
	return result
}

// Unique elimina duplicados basándose en una función de clave
func Unique[T any, K comparable](slice []T, keyFunc func(T) K) []T {
	seen := make(map[K]bool)
	var result []T
	
	for _, item := range slice {
		key := keyFunc(item)
		if !seen[key] {
			seen[key] = true
			result = append(result, item)
		}
	}
	
	return result
}

// Partition divide un slice en dos basándose en un predicado
func Partition[T any](slice []T, predicate func(T) bool) ([]T, []T) {
	var matching, notMatching []T
	
	for _, item := range slice {
		if predicate(item) {
			matching = append(matching, item)
		} else {
			notMatching = append(notMatching, item)
		}
	}
	
	return matching, notMatching
}