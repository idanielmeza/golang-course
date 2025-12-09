package models

// GetID es necesario para que MemoryStorage pueda obtener el ID
func (b *BaseModel) GetID() string {
	return b.ID
}