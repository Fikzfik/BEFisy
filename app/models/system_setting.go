package models

import "time"

// SystemSetting represents the system_settings table
type SystemSetting struct {
	SettingKey   string    `json:"setting_key"`
	SettingValue string    `json:"setting_value"`
	SettingGroup string    `json:"setting_group"`
	Description  string    `json:"description"`
	UpdatedAt    time.Time `json:"updated_at"`
}
