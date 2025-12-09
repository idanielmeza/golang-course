package models

import (
	"time"
)

type BaseModel struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (b *BaseModel) SetID(id string) {
	b.ID = id
}

func (b *BaseModel) UpdateTimestamps() {
	now := time.Now()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
}