package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateCompany(ctx context.Context, c *models.Company) error {
	q := `INSERT INTO companies (id_plan, owner_id, name, status, address, contact, company_type, max_user, user_count, storage_limit_mb, storage_used_mb, subscription_start, subscription_end, is_suspended)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, c.IDPlan, c.OwnerID, c.Name, c.Status, c.Address, c.Contact, c.CompanyType, c.MaxUser, c.UserCount, c.StorageLimitMB, c.StorageUsedMB, c.SubscriptionStart, c.SubscriptionEnd, c.IsSuspended)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	c.IDCompany = uint(id)
	return nil
}

func GetAllCompanies(ctx context.Context) ([]models.Company, error) {
	q := `SELECT id_company, id_plan, owner_id, name, status, address, contact, company_type, max_user, user_count, storage_limit_mb, storage_used_mb, subscription_start, subscription_end, is_suspended, created_at, updated_at, deleted_at 
	      FROM companies WHERE deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var companies []models.Company
	for rows.Next() {
		var c models.Company
		if err := rows.Scan(&c.IDCompany, &c.IDPlan, &c.OwnerID, &c.Name, &c.Status, &c.Address, &c.Contact, &c.CompanyType, &c.MaxUser, &c.UserCount, &c.StorageLimitMB, &c.StorageUsedMB, &c.SubscriptionStart, &c.SubscriptionEnd, &c.IsSuspended, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt); err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}
	return companies, rows.Err()
}

func GetCompanyByID(ctx context.Context, id uint) (*models.Company, error) {
	q := `SELECT id_company, id_plan, owner_id, name, status, address, contact, company_type, max_user, user_count, storage_limit_mb, storage_used_mb, subscription_start, subscription_end, is_suspended, created_at, updated_at, deleted_at 
	      FROM companies WHERE id_company = ? AND deleted_at IS NULL`
	var c models.Company
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&c.IDCompany, &c.IDPlan, &c.OwnerID, &c.Name, &c.Status, &c.Address, &c.Contact, &c.CompanyType, &c.MaxUser, &c.UserCount, &c.StorageLimitMB, &c.StorageUsedMB, &c.SubscriptionStart, &c.SubscriptionEnd, &c.IsSuspended, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCompany(ctx context.Context, c *models.Company) error {
	q := `UPDATE companies SET id_plan=?, owner_id=?, name=?, status=?, address=?, contact=?, company_type=?, max_user=?, user_count=?, storage_limit_mb=?, storage_used_mb=?, subscription_start=?, subscription_end=?, is_suspended=? 
	      WHERE id_company=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, c.IDPlan, c.OwnerID, c.Name, c.Status, c.Address, c.Contact, c.CompanyType, c.MaxUser, c.UserCount, c.StorageLimitMB, c.StorageUsedMB, c.SubscriptionStart, c.SubscriptionEnd, c.IsSuspended, c.IDCompany)
	return err
}

func DeleteCompany(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE companies SET deleted_at = CURRENT_TIMESTAMP WHERE id_company = ?`, id)
	return err
}
