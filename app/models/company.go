package models

import "time"

type Company struct {
	IDCompany      uint       `json:"id_company"`
	IDPlan         *uint      `json:"id_plan"`
	PlanName       string     `json:"plan_name"`
	Name           string     `json:"name"`
	Status         string     `json:"status"` // active, inactive, suspended
	CompanyType    string     `json:"company_type"`
	Address        string     `json:"address"`
	Contact        string     `json:"contact"`
	MaxUser        int        `json:"max_user"`
	StorageLimitMB int        `json:"storage_limit_mb"`
	SubscriptionEnd *time.Time `json:"subscription_end"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
}
