package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreatePlan(ctx context.Context, p *models.Plan) error {
	q := `INSERT INTO plans (name, description, price, max_user, storage_limit_mb, is_active) VALUES (?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, p.Name, p.Description, p.Price, p.MaxUser, p.StorageLimitMB, p.IsActive)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	p.IDPlan = uint(id)
	return nil
}

func GetAllPlans(ctx context.Context) ([]models.Plan, error) {
	q := `SELECT id_plan, name, description, price, max_user, storage_limit_mb, is_active, created_at FROM plans`
	rows, err := database.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var plans []models.Plan
	for rows.Next() {
		var p models.Plan
		if err := rows.Scan(&p.IDPlan, &p.Name, &p.Description, &p.Price, &p.MaxUser, &p.StorageLimitMB, &p.IsActive, &p.CreatedAt); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func GetPlanByID(ctx context.Context, id uint) (*models.Plan, error) {
	q := `SELECT id_plan, name, description, price, max_user, storage_limit_mb, is_active, created_at FROM plans WHERE id_plan = ?`
	var p models.Plan
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&p.IDPlan, &p.Name, &p.Description, &p.Price, &p.MaxUser, &p.StorageLimitMB, &p.IsActive, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdatePlan(ctx context.Context, p *models.Plan) error {
	q := `UPDATE plans SET name=?, description=?, price=?, max_user=?, storage_limit_mb=?, is_active=? WHERE id_plan=?`
	_, err := database.DB.ExecContext(ctx, q, p.Name, p.Description, p.Price, p.MaxUser, p.StorageLimitMB, p.IsActive, p.IDPlan)
	return err
}
