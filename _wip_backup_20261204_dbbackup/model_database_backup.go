package model

import (
	"time"

	"gorm.io/gorm"
)

// DatabaseBackup 数据库备份记录
type DatabaseBackup struct {
	gorm.Model
	BackupName   string    `gorm:"size:255;not null" json:"backup_name"`
	BackupPath   string    `gorm:"size:255;not null" json:"backup_path"`
	BackupType   string    `gorm:"size:50;not null" json:"backup_type"`
	BackupTime   time.Time `gorm:"not null" json:"backup_time"`
	BackupSize   int64     `gorm:"not null" json:"backup_size"`
	BackupStatus int       `gorm:"not null;default:1" json:"backup_status"`
	BackupUser   string    `gorm:"size:50" json:"backup_user"`
	BackupRemark string    `gorm:"size:500" json:"backup_remark"`
}
