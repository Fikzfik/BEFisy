package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateRolePermission(ctx context.Context, rp *models.RolePermission) error {
	q := `INSERT INTO role_permissions (id_role, id_module, can_create, can_read, can_update, can_delete) VALUES (?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, rp.IDRole, rp.IDModule, rp.CanCreate, rp.CanRead, rp.CanUpdate, rp.CanDelete)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	rp.IDRolePermission = uint(id)
	return nil
}

func GetRolePermissionsByRole(ctx context.Context, roleID uint) ([]models.RolePermission, error) {
	q := `SELECT id_role_permission, id_role, id_module, can_create, can_read, can_update, can_delete FROM role_permissions WHERE id_role = ?`
	rows, err := database.DB.QueryContext(ctx, q, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var perms []models.RolePermission
	for rows.Next() {
		var rp models.RolePermission
		if err := rows.Scan(&rp.IDRolePermission, &rp.IDRole, &rp.IDModule, &rp.CanCreate, &rp.CanRead, &rp.CanUpdate, &rp.CanDelete); err != nil {
			return nil, err
		}
		perms = append(perms, rp)
	}
	return perms, rows.Err()
}

func UpdateRolePermission(ctx context.Context, rp *models.RolePermission) error {
	q := `UPDATE role_permissions SET id_module=?, can_create=?, can_read=?, can_update=?, can_delete=? WHERE id_role_permission=?`
	_, err := database.DB.ExecContext(ctx, q, rp.IDModule, rp.CanCreate, rp.CanRead, rp.CanUpdate, rp.CanDelete, rp.IDRolePermission)
	return err
}

func DeleteRolePermission(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `DELETE FROM role_permissions WHERE id_role_permission=?`, id)
	return err
}
