package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateFile(ctx context.Context, f *models.File) error {
	q := `INSERT INTO files (company_id, uploaded_by, file_name, file_path, file_size_mb) VALUES (?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, f.CompanyID, f.UploadedBy, f.FileName, f.FilePath, f.FileSizeMB)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	f.IDFile = uint(id)
	return nil
}

func GetFilesByCompany(ctx context.Context, companyID uint) ([]models.File, error) {
	q := `SELECT id_file, company_id, uploaded_by, file_name, file_path, file_size_mb, created_at FROM files WHERE company_id = ?`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var files []models.File
	for rows.Next() {
		var f models.File
		if err := rows.Scan(&f.IDFile, &f.CompanyID, &f.UploadedBy, &f.FileName, &f.FilePath, &f.FileSizeMB, &f.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func DeleteFile(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `DELETE FROM files WHERE id_file = ?`, id)
	return err
}
