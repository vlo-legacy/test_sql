package models

import (
	"time"
)

// Country represents the country table structure
type Country struct {
	ID          string    `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	Description *string   `json:"description" db:"description"`
	ImageURL    *string   `json:"image_url" db:"image_url"`
	Name        string    `json:"name" db:"name"`
	Ordinal     int       `json:"ordinal" db:"ordinal"`
	PhoneCode   *string   `json:"phone_code" db:"phone_code"`
	Status      int       `json:"status" db:"status"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
