package models

import "time"

type Company struct {
	IDCompany        uint       `json:"id_company"`
	IDPlan           *uint      `json:"id_plan"`
	OwnerID          *uint      `json:"owner_id"`
	Name             string     `json:"name"`
	Status           string     `json:"status"` // active, inactive, suspended
	CompanyType      string     `json:"company_type"`
	Address          string     `json:"address"`
	Contact          string     `json:"contact"`
	MaxUser          int        `json:"max_user"`
	UserCount        int        `json:"user_count"`
	StorageLimitMB   int        `json:"storage_limit_mb"`
	StorageUsedMB    int        `json:"storage_used_mb"`
	SubscriptionStart *time.Time `json:"subscription_start"`
	SubscriptionEnd   *time.Time `json:"subscription_end"`
	IsSuspended      bool       `json:"is_suspended"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`
}
