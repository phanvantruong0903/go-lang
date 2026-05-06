package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id" db:"id" example:"9a8ca084-8726-4fa4-a8d8-a70fbd707b85"`
	Username     string    `json:"username" db:"username" example:"vantruong"`
	Email        string    `json:"email" db:"email" example:"truongpvse173394@fpt.edu.vn" `
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"  example:"2026-01-01T00:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"  example:"2026-01-01T00:00:00Z"`
}
