package models

import (
	"encoding/json"
	"time"
)

type ActivityLog struct {
	IDLog      uint            `json:"id_log"`
	UserID     *uint           `json:"user_id"`
	CompanyID  *uint           `json:"company_id"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   *uint           `json:"target_id"`
	Description string          `json:"description"`
	IPAddress  string          `json:"ip_address"`
	UserAgent  string          `json:"user_agent"`
	OldData    json.RawMessage `json:"old_data"`
	NewData    json.RawMessage `json:"new_data"`
	CreatedAt  time.Time       `json:"created_at"`
}
