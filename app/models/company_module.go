package models

import "time"

type CompanyModule struct {
	IDCompanyModule uint      `json:"id_company_module"`
	IDCompany       uint      `json:"id_company"`
	IDModule        uint      `json:"id_module"`
	Status          string    `json:"status"` // active, inactive
	CreatedAt       time.Time `json:"created_at"`
}
