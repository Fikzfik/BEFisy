package repository

import (
	"context"
	"database/sql"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateRole(ctx context.Context, role *models.Role) error {
	q := `INSERT INTO roles (name, description) VALUES (?, ?)`
	res, err := database.DB.ExecContext(ctx, q, role.Name, role.Description)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	role.IDRole = uint(id)
	return nil
}

func GetAllRoles(ctx context.Context) ([]models.Role, error) {
	rows, err := database.DB.QueryContext(ctx, `SELECT id_role, name, description FROM roles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []models.Role
	for rows.Next() {
		var role models.Role
		var desc sql.NullString
		if err := rows.Scan(&role.IDRole, &role.Name, &desc); err != nil {
			return nil, err
		}
		role.Description = desc.String
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func GetRoleByID(ctx context.Context, id uint) (*models.Role, error) {
	var role models.Role
	var desc sql.NullString
	err := database.DB.QueryRowContext(ctx, `SELECT id_role, name, description FROM roles WHERE id_role = ?`, id).Scan(&role.IDRole, &role.Name, &desc)
	if err != nil {
		return nil, err
	}
	role.Description = desc.String
	return &role, nil
}

func UpdateRole(ctx context.Context, role *models.Role) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE roles SET name=?, description=? WHERE id_role=?`, role.Name, role.Description, role.IDRole)
	return err
}

func DeleteRole(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `DELETE FROM roles WHERE id_role=?`, id)
	return err
}
