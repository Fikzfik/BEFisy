package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateCompanyModule(ctx context.Context, cm *models.CompanyModule) error {
	q := `INSERT INTO company_modules (id_company, id_module, status) VALUES (?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, cm.IDCompany, cm.IDModule, cm.Status)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	cm.IDCompanyModule = uint(id)
	return nil
}

func GetCompanyModulesByCompany(ctx context.Context, companyID uint) ([]models.CompanyModule, error) {
	q := `SELECT id_company_module, id_company, id_module, status, created_at FROM company_modules WHERE id_company = ?`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cms []models.CompanyModule
	for rows.Next() {
		var cm models.CompanyModule
		if err := rows.Scan(&cm.IDCompanyModule, &cm.IDCompany, &cm.IDModule, &cm.Status, &cm.CreatedAt); err != nil {
			return nil, err
		}
		cms = append(cms, cm)
	}
	return cms, rows.Err()
}

func UpdateCompanyModuleStatus(ctx context.Context, id uint, status string) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE company_modules SET status=? WHERE id_company_module=?`, status, id)
	return err
}

func DeleteCompanyModule(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `DELETE FROM company_modules WHERE id_company_module=?`, id)
	return err
}
