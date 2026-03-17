package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateCategory(ctx context.Context, c *models.Category) error {
	q := `INSERT INTO categories (company_id, name, description, icon, created_by) VALUES (?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, c.CompanyID, c.Name, c.Description, c.Icon, c.CreatedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	c.IDCategory = uint(id)
	return nil
}

func GetAllCategories(ctx context.Context, companyID uint) ([]models.Category, error) {
	q := `SELECT id_category, company_id, name, description, icon, created_by, created_at, updated_at, deleted_at FROM categories WHERE company_id = ? AND deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.IDCategory, &c.CompanyID, &c.Name, &c.Description, &c.Icon, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func GetCategoryByID(ctx context.Context, id uint) (*models.Category, error) {
	q := `SELECT id_category, company_id, name, description, icon, created_by, created_at, updated_at, deleted_at FROM categories WHERE id_category = ? AND deleted_at IS NULL`
	var c models.Category
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&c.IDCategory, &c.CompanyID, &c.Name, &c.Description, &c.Icon, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCategory(ctx context.Context, c *models.Category) error {
	q := `UPDATE categories SET name=?, description=?, icon=?, created_by=? WHERE id_category=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, c.Name, c.Description, c.Icon, c.CreatedBy, c.IDCategory)
	return err
}

func DeleteCategory(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE categories SET deleted_at = CURRENT_TIMESTAMP WHERE id_category = ?`, id)
	return err
}
