package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateInventoryItem(ctx context.Context, item *models.InventoryItem) error {
	q := `INSERT INTO inventory_items (company_id, name, sku, category_id, supplier_id, unit, min_stock, stock_total, stock_available, price, status, created_by)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, item.CompanyID, item.Name, item.SKU, item.CategoryID, item.SupplierID, item.Unit, item.MinStock, item.StockTotal, item.StockAvailable, item.Price, item.Status, item.CreatedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	item.IDInventory = uint(id)
	return nil
}

func GetAllInventoryItems(ctx context.Context, companyID uint) ([]models.InventoryItem, error) {
	q := `SELECT id_inventory, company_id, name, sku, category_id, supplier_id, unit, min_stock, stock_total, stock_available, price, status, created_by, created_at, updated_at, deleted_at
		  FROM inventory_items WHERE company_id = ? AND deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.InventoryItem
	for rows.Next() {
		var item models.InventoryItem
		if err := rows.Scan(&item.IDInventory, &item.CompanyID, &item.Name, &item.SKU, &item.CategoryID, &item.SupplierID, &item.Unit, &item.MinStock, &item.StockTotal, &item.StockAvailable, &item.Price, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetInventoryItemByID(ctx context.Context, id uint) (*models.InventoryItem, error) {
	q := `SELECT id_inventory, company_id, name, sku, category_id, supplier_id, unit, min_stock, stock_total, stock_available, price, status, created_by, created_at, updated_at, deleted_at
		  FROM inventory_items WHERE id_inventory = ? AND deleted_at IS NULL`
	var item models.InventoryItem
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&item.IDInventory, &item.CompanyID, &item.Name, &item.SKU, &item.CategoryID, &item.SupplierID, &item.Unit, &item.MinStock, &item.StockTotal, &item.StockAvailable, &item.Price, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func UpdateInventoryItem(ctx context.Context, item *models.InventoryItem) error {
	q := `UPDATE inventory_items SET name=?, sku=?, category_id=?, supplier_id=?, unit=?, min_stock=?, stock_total=?, stock_available=?, price=?, status=?, created_by=?
		  WHERE id_inventory=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, item.Name, item.SKU, item.CategoryID, item.SupplierID, item.Unit, item.MinStock, item.StockTotal, item.StockAvailable, item.Price, item.Status, item.CreatedBy, item.IDInventory)
	return err
}

func DeleteInventoryItem(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE inventory_items SET deleted_at = CURRENT_TIMESTAMP WHERE id_inventory = ?`, id)
	return err
}
