package models

import (
	"time"
)

type InventoryItem struct {
	IDInventory    uint       `json:"id_inventory"`
	CompanyID      uint       `json:"company_id"`
	Name           string     `json:"name"`
	SKU            string     `json:"sku"`
	CategoryID     *uint      `json:"category_id"`
	SupplierID     *uint      `json:"supplier_id"`
	Unit           string     `json:"unit"`
	MinStock       int        `json:"min_stock"`
	StockTotal     int        `json:"stock_total"`
	StockAvailable int        `json:"stock_available"`
	Price          float64    `json:"price"`
	Status         string     `json:"status"` // available, out_of_stock
	CreatedBy      *uint      `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at"`
}
