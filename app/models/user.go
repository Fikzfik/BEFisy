package models

import "time"

type User struct {
	IDUser    uint       `json:"id_user"`
	IDCompany *uint      `json:"id_company"`
	IDRole    uint       `json:"id_role"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"` // never expose password in JSON response
	Phone     string     `json:"phone"`
	AvatarURL string     `json:"avatar_url"`
	Status        string     `json:"status"` // active, inactive
	OTPCode       string     `json:"otp_code,omitempty"`
	OTPExpiresAt  *time.Time `json:"otp_expires_at,omitempty"`
	LastLogin     *time.Time `json:"last_login"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}
