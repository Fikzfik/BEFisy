package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateLoginLog(ctx context.Context, l *models.LoginLog) error {
	q := `INSERT INTO login_logs (user_id, ip_address, device) VALUES (?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, l.UserID, l.IPAddress, l.Device)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	l.IDLoginLog = uint(id)
	return nil
}

func GetLoginLogsByUser(ctx context.Context, userID uint) ([]models.LoginLog, error) {
	q := `SELECT id_login_log, user_id, ip_address, device, login_at FROM login_logs WHERE user_id = ? ORDER BY login_at DESC`
	rows, err := database.DB.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []models.LoginLog
	for rows.Next() {
		var l models.LoginLog
		if err := rows.Scan(&l.IDLoginLog, &l.UserID, &l.IPAddress, &l.Device, &l.LoginAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
