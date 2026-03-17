package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateActivityLog(ctx context.Context, log *models.ActivityLog) error {
	q := `INSERT INTO activity_logs (user_id, company_id, action, target_type, target_id, description, ip_address, user_agent, old_data, new_data) 
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	
	res, err := database.DB.ExecContext(ctx, q, log.UserID, log.CompanyID, log.Action, log.TargetType, log.TargetID, log.Description, log.IPAddress, log.UserAgent, log.OldData, log.NewData)
	if err != nil {
		return err
	}
	
	id, _ := res.LastInsertId()
	log.IDLog = uint(id)
	return nil
}

func GetActivityLogByID(ctx context.Context, id uint) (*models.ActivityLog, error) {
	q := `SELECT id_log, user_id, company_id, action, target_type, target_id, description, ip_address, user_agent, old_data, new_data, created_at 
		  FROM activity_logs WHERE id_log = ?`
	var log models.ActivityLog
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&log.IDLog, &log.UserID, &log.CompanyID, &log.Action, &log.TargetType, &log.TargetID, &log.Description, &log.IPAddress, &log.UserAgent, &log.OldData, &log.NewData, &log.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func GetAllActivityLogs(ctx context.Context) ([]models.ActivityLog, error) {
	q := `SELECT id_log, user_id, company_id, action, target_type, target_id, description, ip_address, user_agent, old_data, new_data, created_at 
		  FROM activity_logs ORDER BY created_at DESC`
	rows, err := database.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(&log.IDLog, &log.UserID, &log.CompanyID, &log.Action, &log.TargetType, &log.TargetID, &log.Description, &log.IPAddress, &log.UserAgent, &log.OldData, &log.NewData, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

func GetActivityLogsByCompany(ctx context.Context, companyID uint) ([]models.ActivityLog, error) {
	q := `SELECT id_log, user_id, company_id, action, target_type, target_id, description, ip_address, user_agent, old_data, new_data, created_at 
		  FROM activity_logs WHERE company_id = ? ORDER BY created_at DESC`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(&log.IDLog, &log.UserID, &log.CompanyID, &log.Action, &log.TargetType, &log.TargetID, &log.Description, &log.IPAddress, &log.UserAgent, &log.OldData, &log.NewData, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

func GetActivityLogsByUser(ctx context.Context, userID uint) ([]models.ActivityLog, error) {
	q := `SELECT id_log, user_id, company_id, action, target_type, target_id, description, ip_address, user_agent, old_data, new_data, created_at 
		  FROM activity_logs WHERE user_id = ? ORDER BY created_at DESC`
	rows, err := database.DB.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(&log.IDLog, &log.UserID, &log.CompanyID, &log.Action, &log.TargetType, &log.TargetID, &log.Description, &log.IPAddress, &log.UserAgent, &log.OldData, &log.NewData, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
