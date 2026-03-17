package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateSupplier(ctx context.Context, s *models.Supplier) error {
	q := `INSERT INTO suppliers (company_id, name, phone, address, created_by) VALUES (?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, s.CompanyID, s.Name, s.Phone, s.Address, s.CreatedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	s.IDSupplier = uint(id)
	return nil
}

func GetAllSuppliers(ctx context.Context, companyID uint) ([]models.Supplier, error) {
	q := `SELECT id_supplier, company_id, name, phone, address, created_by, created_at, updated_at, deleted_at FROM suppliers WHERE company_id = ? AND deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var suppliers []models.Supplier
	for rows.Next() {
		var s models.Supplier
		if err := rows.Scan(&s.IDSupplier, &s.CompanyID, &s.Name, &s.Phone, &s.Address, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt, &s.DeletedAt); err != nil {
			return nil, err
		}
		suppliers = append(suppliers, s)
	}
	return suppliers, rows.Err()
}

func GetSupplierByID(ctx context.Context, id uint) (*models.Supplier, error) {
	q := `SELECT id_supplier, company_id, name, phone, address, created_by, created_at, updated_at, deleted_at FROM suppliers WHERE id_supplier = ? AND deleted_at IS NULL`
	var s models.Supplier
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&s.IDSupplier, &s.CompanyID, &s.Name, &s.Phone, &s.Address, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt, &s.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func UpdateSupplier(ctx context.Context, s *models.Supplier) error {
	q := `UPDATE suppliers SET name=?, phone=?, address=?, created_by=? WHERE id_supplier=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, s.Name, s.Phone, s.Address, s.CreatedBy, s.IDSupplier)
	return err
}

func DeleteSupplier(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE suppliers SET deleted_at = CURRENT_TIMESTAMP WHERE id_supplier = ?`, id)
	return err
}
