package storage

type Entity interface {
	SetID(string)
	UpdateTimestamps()
}

type Validator interface {
	Validate() error
}

type Storage[T Entity] interface {
	Save(item T) error
	FindByID(id string) (T, error)
	FindAll() []T
	Delete(id string) error
	Update(id string, item T) error
}