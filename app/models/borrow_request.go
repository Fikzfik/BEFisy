package models

import "time"

type BorrowRequest struct {
	IDBorrow    uint       `json:"id_borrow"`
	CompanyID   uint       `json:"company_id"`
	UserID      uint       `json:"user_id"`
	InventoryID uint       `json:"inventory_id"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"status"` // pending, approved, rejected, returned
	RequestDate time.Time  `json:"request_date"`
	ActionDate  *time.Time `json:"action_date"`
	ActionBy    *uint      `json:"action_by"`
	ReturnDate  *time.Time `json:"return_date"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Optional relations for response
	User      *User          `json:"user,omitempty"`
	Inventory *InventoryItem `json:"inventory,omitempty"`
}
