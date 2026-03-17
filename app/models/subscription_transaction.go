package models

import "time"

type SubscriptionTransaction struct {
	IDTransaction uint       `json:"id_transaction"`
	IDCompany     uint       `json:"id_company"`
	Status        string     `json:"status"` // paid, pending, failed
	PaymentMethod string     `json:"payment_method"`
	Price         float64    `json:"price"`
	PeriodStart   *time.Time `json:"period_start"`
	PeriodEnd     *time.Time `json:"period_end"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at"`
}
