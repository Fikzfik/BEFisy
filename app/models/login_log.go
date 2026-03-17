package models

import "time"

type LoginLog struct {
	IDLoginLog uint      `json:"id_login_log"`
	UserID     *uint     `json:"user_id"`
	IPAddress  string    `json:"ip_address"`
	Device     string    `json:"device"`
	LoginAt    time.Time `json:"login_at"`
}
