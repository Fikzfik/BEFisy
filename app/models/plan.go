package models

import "time"

type Plan struct {
	IDPlan         uint      `json:"id_plan"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Price          float64   `json:"price"`
	MaxUser        int       `json:"max_user"`
	StorageLimitMB int       `json:"storage_limit_mb"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}
