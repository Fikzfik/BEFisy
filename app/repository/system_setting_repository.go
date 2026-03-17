package repository

import (
	"context"
	"database/sql"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateSystemSetting(ctx context.Context, setting *models.SystemSetting) error {
	query := `INSERT INTO system_settings (setting_key, setting_value, setting_group, description) 
			  VALUES (?, ?, ?, ?)`
	_, err := database.DB.ExecContext(ctx, query, setting.SettingKey, setting.SettingValue, setting.SettingGroup, setting.Description)
	return err
}

func UpdateSystemSetting(ctx context.Context, setting *models.SystemSetting) error {
	query := `UPDATE system_settings 
			  SET setting_value = ?, setting_group = ?, description = ? 
			  WHERE setting_key = ?`
	_, err := database.DB.ExecContext(ctx, query, setting.SettingValue, setting.SettingGroup, setting.Description, setting.SettingKey)
	return err
}

func DeleteSystemSetting(ctx context.Context, key string) error {
	query := `DELETE FROM system_settings WHERE setting_key = ?`
	_, err := database.DB.ExecContext(ctx, query, key)
	return err
}

func GetSystemSettingByKey(ctx context.Context, key string) (*models.SystemSetting, error) {
	query := `SELECT setting_key, setting_value, setting_group, description, updated_at 
			  FROM system_settings WHERE setting_key = ?`
	row := database.DB.QueryRowContext(ctx, query, key)

	var setting models.SystemSetting
	var desc sql.NullString
	var group sql.NullString
	
	err := row.Scan(&setting.SettingKey, &setting.SettingValue, &group, &desc, &setting.UpdatedAt)
	if err != nil {
		return nil, err
	}
	
	if desc.Valid {
		setting.Description = desc.String
	}
	if group.Valid {
		setting.SettingGroup = group.String
	}
	
	return &setting, nil
}

func GetAllSystemSettings(ctx context.Context) ([]models.SystemSetting, error) {
	query := `SELECT setting_key, setting_value, setting_group, description, updated_at 
			  FROM system_settings`
	rows, err := database.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var settings []models.SystemSetting
	for rows.Next() {
		var setting models.SystemSetting
		var desc sql.NullString
		var group sql.NullString
		
		if err := rows.Scan(&setting.SettingKey, &setting.SettingValue, &group, &desc, &setting.UpdatedAt); err != nil {
			return nil, err
		}
		
		if desc.Valid {
			setting.Description = desc.String
		}
		if group.Valid {
			setting.SettingGroup = group.String
		}
		
		settings = append(settings, setting)
	}
	return settings, rows.Err()
}

func GetSystemSettingsByGroup(ctx context.Context, groupName string) ([]models.SystemSetting, error) {
	query := `SELECT setting_key, setting_value, setting_group, description, updated_at 
			  FROM system_settings WHERE setting_group = ?`
	rows, err := database.DB.QueryContext(ctx, query, groupName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var settings []models.SystemSetting
	for rows.Next() {
		var setting models.SystemSetting
		var desc sql.NullString
		var group sql.NullString
		
		if err := rows.Scan(&setting.SettingKey, &setting.SettingValue, &group, &desc, &setting.UpdatedAt); err != nil {
			return nil, err
		}
		
		if desc.Valid {
			setting.Description = desc.String
		}
		if group.Valid {
			setting.SettingGroup = group.String
		}
		
		settings = append(settings, setting)
	}
	return settings, rows.Err()
}
