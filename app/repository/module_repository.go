package repository

import (
	"context"
	"database/sql"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateModule(ctx context.Context, m *models.Module) error {
	q := `INSERT INTO modules (name, description, icon, is_active) VALUES (?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, m.Name, m.Description, m.Icon, m.IsActive)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	m.IDModule = uint(id)
	return nil
}

func GetAllModules(ctx context.Context) ([]models.Module, error) {
	q := `SELECT id_module, name, description, icon, is_active, created_at, updated_at, deleted_at FROM modules WHERE deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var modules []models.Module
	for rows.Next() {
		var m models.Module
		var desc, icon sql.NullString
		if err := rows.Scan(&m.IDModule, &m.Name, &desc, &icon, &m.IsActive, &m.CreatedAt, &m.UpdatedAt, &m.DeletedAt); err != nil {
			return nil, err
		}
		m.Description = desc.String; m.Icon = icon.String
		modules = append(modules, m)
	}
	return modules, rows.Err()
}

func GetModuleByID(ctx context.Context, id uint) (*models.Module, error) {
	q := `SELECT id_module, name, description, icon, is_active, created_at, updated_at, deleted_at FROM modules WHERE id_module = ? AND deleted_at IS NULL`
	var m models.Module
	var desc, icon sql.NullString
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&m.IDModule, &m.Name, &desc, &icon, &m.IsActive, &m.CreatedAt, &m.UpdatedAt, &m.DeletedAt)
	if err != nil {
		return nil, err
	}
	m.Description = desc.String; m.Icon = icon.String
	return &m, nil
}

func UpdateModule(ctx context.Context, m *models.Module) error {
	q := `UPDATE modules SET name=?, description=?, icon=?, is_active=? WHERE id_module=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, m.Name, m.Description, m.Icon, m.IsActive, m.IDModule)
	return err
}

func DeleteModule(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE modules SET deleted_at = CURRENT_TIMESTAMP WHERE id_module = ?`, id)
	return err
}
