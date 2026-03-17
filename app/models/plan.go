package models

import "time"

type Plan struct {
	IDPlan                   uint      `json:"id_plan"`
	Name                     string    `json:"name"`
	Description              string    `json:"description"`
	Price                    float64   `json:"price"`
	MaxUser                  int       `json:"max_user"`
	StorageLimitMB           int       `json:"storage_limit_mb"`
	FeatureModules           int       `json:"feature_modules"`
	FeatureReports           bool      `json:"feature_reports"`
	FeatureAPI               bool      `json:"feature_api"`
	FeaturePrioritySupport   bool      `json:"feature_priority_support"`
	FeatureCustomIntegration bool      `json:"feature_custom_integration"`
	FeatureAccountManager    bool      `json:"feature_account_manager"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
}
