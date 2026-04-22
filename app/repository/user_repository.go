package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
	"fmt"
)

func CreateUser(ctx context.Context, u *models.User) error {
	q := `INSERT INTO users (id_company, id_role, name, email, password, phone, avatar_url, otp_code, otp_expires_at, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, u.IDCompany, u.IDRole, u.Name, u.Email, u.Password, u.Phone, u.AvatarURL, u.OTPCode, u.OTPExpiresAt, u.Status)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	u.IDUser = uint(id)
	return nil
}

func GetAllUsers(ctx context.Context, companyID uint) ([]models.User, error) {
	q := `SELECT id_user, id_company, id_role, name, email, phone, avatar_url, otp_code, otp_expires_at, status, created_at, updated_at, deleted_at 
		  FROM users 
		  WHERE id_company = ? AND deleted_at IS NULL`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.IDUser, &u.IDCompany, &u.IDRole, &u.Name, &u.Email, &u.Phone, &u.AvatarURL, &u.OTPCode, &u.OTPExpiresAt, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	q := `SELECT id_user, id_company, id_role, name, email, phone, avatar_url, otp_code, otp_expires_at, status, created_at, updated_at, deleted_at FROM users WHERE id_user = ? AND deleted_at IS NULL`
	var u models.User
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&u.IDUser, &u.IDCompany, &u.IDRole, &u.Name, &u.Email, &u.Phone, &u.AvatarURL, &u.OTPCode, &u.OTPExpiresAt, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	q := `SELECT id_user, id_company, id_role, name, email, password, phone, avatar_url, otp_code, otp_expires_at, status, created_at, updated_at, deleted_at FROM users WHERE email = ? AND deleted_at IS NULL`
	var u models.User
	err := database.DB.QueryRowContext(ctx, q, email).Scan(&u.IDUser, &u.IDCompany, &u.IDRole, &u.Name, &u.Email, &u.Password, &u.Phone, &u.AvatarURL, &u.OTPCode, &u.OTPExpiresAt, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err != nil {
		fmt.Printf("[REPO DEBUG] Error GetUserByEmail for %s: %v\n", email, err)
		return nil, err
	}
	return &u, nil
}

func UpdateUser(ctx context.Context, u *models.User) error {
	q := `UPDATE users SET id_company=?, id_role=?, name=?, email=?, phone=?, avatar_url=?, otp_code=?, otp_expires_at=?, status=? WHERE id_user=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, u.IDCompany, u.IDRole, u.Name, u.Email, u.Phone, u.AvatarURL, u.OTPCode, u.OTPExpiresAt, u.Status, u.IDUser)
	return err
}

func DeleteUser(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE users SET deleted_at = CURRENT_TIMESTAMP WHERE id_user = ?`, id)
	return err
}
