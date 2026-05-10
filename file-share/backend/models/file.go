package models

import "time"

type File struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	FileName     string    `json:"file_name" gorm:"column:file_name;type:varchar(255);not null"`
	StoredName   string    `json:"stored_name" gorm:"column:stored_name;type:varchar(255);not null;unique"`
	FilePath     string    `json:"file_path" gorm:"column:file_path;type:varchar(500);not null"`
	FileSize     int64     `json:"file_size" gorm:"column:file_size;type:bigint;not null"`
	FileType     string    `json:"file_type" gorm:"column:file_type;type:varchar(100)"`
	UploadTime   time.Time `json:"upload_time" gorm:"column:upload_time;type:datetime;not null"`
}

func (File) TableName() string {
	return "files"
}
