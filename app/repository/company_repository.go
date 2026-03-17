package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateCompany(ctx context.Context, c *models.Company) error {
	q := `INSERT INTO companies (id_plan, name, status, address, contact, company_type, max_user, storage_limit_mb, subscription_end)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, c.IDPlan, c.Name, c.Status, c.Address, c.Contact, c.CompanyType, c.MaxUser, c.StorageLimitMB, c.SubscriptionEnd)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	c.IDCompany = uint(id)
	return nil
}

func GetAllCompanies(ctx context.Context) ([]models.Company, error) {
	q := `SELECT c.id_company, c.id_plan, p.name as plan_name, c.name, c.status, c.address, c.contact, c.company_type, c.max_user, c.storage_limit_mb, c.subscription_end, c.created_at, c.updated_at, c.deleted_at 
	      FROM companies c
		  LEFT JOIN plans p ON c.id_plan = p.id_plan
		  WHERE c.deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var companies []models.Company
	for rows.Next() {
		var c models.Company
		if err := rows.Scan(&c.IDCompany, &c.IDPlan, &c.PlanName, &c.Name, &c.Status, &c.Address, &c.Contact, &c.CompanyType, &c.MaxUser, &c.StorageLimitMB, &c.SubscriptionEnd, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt); err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}
	return companies, rows.Err()
}

func GetCompanyByID(ctx context.Context, id uint) (*models.Company, error) {
	q := `SELECT c.id_company, c.id_plan, p.name as plan_name, c.name, c.status, c.address, c.contact, c.company_type, c.max_user, c.storage_limit_mb, c.subscription_end, c.created_at, c.updated_at, c.deleted_at 
	      FROM companies c
		  LEFT JOIN plans p ON c.id_plan = p.id_plan
		  WHERE c.id_company = ? AND c.deleted_at IS NULL`
	var c models.Company
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&c.IDCompany, &c.IDPlan, &c.PlanName, &c.Name, &c.Status, &c.Address, &c.Contact, &c.CompanyType, &c.MaxUser, &c.StorageLimitMB, &c.SubscriptionEnd, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCompany(ctx context.Context, c *models.Company) error {
	q := `UPDATE companies SET id_plan=?, name=?, status=?, address=?, contact=?, company_type=?, max_user=?, storage_limit_mb=?, subscription_end=? 
	      WHERE id_company=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, c.IDPlan, c.Name, c.Status, c.Address, c.Contact, c.CompanyType, c.MaxUser, c.StorageLimitMB, c.SubscriptionEnd, c.IDCompany)
	return err
}

func DeleteCompany(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE companies SET deleted_at = CURRENT_TIMESTAMP WHERE id_company = ?`, id)
	return err
}
