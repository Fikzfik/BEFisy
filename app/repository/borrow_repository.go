package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateBorrowRequest(ctx context.Context, b *models.BorrowRequest) error {
	q := `INSERT INTO borrow_requests (company_id, user_id, inventory_id, quantity, status, notes)
		  VALUES (?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, b.CompanyID, b.UserID, b.InventoryID, b.Quantity, b.Status, b.Notes)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	b.IDBorrow = uint(id)
	return nil
}

func GetAllBorrowRequests(ctx context.Context, companyID uint) ([]models.BorrowRequest, error) {
	q := `SELECT b.id_borrow, b.company_id, b.user_id, b.inventory_id, b.quantity, b.status, b.request_date, b.action_date, b.action_by, b.return_date, b.notes, b.created_at, b.updated_at,
		  u.name as user_name, i.name as item_name
		  FROM borrow_requests b
		  JOIN users u ON b.user_id = u.id_user
		  JOIN inventory_items i ON b.inventory_id = i.id_inventory
		  WHERE b.company_id = ?
		  ORDER BY b.created_at DESC`
	
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []models.BorrowRequest
	for rows.Next() {
		var b models.BorrowRequest
		var userName, itemName string
		if err := rows.Scan(&b.IDBorrow, &b.CompanyID, &b.UserID, &b.InventoryID, &b.Quantity, &b.Status, &b.RequestDate, &b.ActionDate, &b.ActionBy, &b.ReturnDate, &b.Notes, &b.CreatedAt, &b.UpdatedAt, &userName, &itemName); err != nil {
			return nil, err
		}
		
		// Fill nested pointers for easier frontend consumption
		b.User = &models.User{Name: userName}
		b.Inventory = &models.InventoryItem{Name: itemName}
		
		requests = append(requests, b)
	}
	return requests, nil
}

func GetBorrowRequestByID(ctx context.Context, id uint) (*models.BorrowRequest, error) {
	q := `SELECT id_borrow, company_id, user_id, inventory_id, quantity, status, request_date, action_date, action_by, return_date, notes, created_at, updated_at
		  FROM borrow_requests WHERE id_borrow = ?`
	var b models.BorrowRequest
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&b.IDBorrow, &b.CompanyID, &b.UserID, &b.InventoryID, &b.Quantity, &b.Status, &b.RequestDate, &b.ActionDate, &b.ActionBy, &b.ReturnDate, &b.Notes, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func UpdateBorrowRequest(ctx context.Context, b *models.BorrowRequest) error {
	q := `UPDATE borrow_requests SET status=?, action_date=?, action_by=?, return_date=?, notes=?
		  WHERE id_borrow=?`
	_, err := database.DB.ExecContext(ctx, q, b.Status, b.ActionDate, b.ActionBy, b.ReturnDate, b.Notes, b.IDBorrow)
	return err
}
