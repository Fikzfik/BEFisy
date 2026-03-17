package models

import "time"

type File struct {
	IDFile     uint      `json:"id_file"`
	CompanyID  uint      `json:"company_id"`
	UploadedBy *uint     `json:"uploaded_by"`
	FileName   string    `json:"file_name"`
	FilePath   string    `json:"file_path"`
	FileSizeMB int       `json:"file_size_mb"`
	CreatedAt  time.Time `json:"created_at"`
}
