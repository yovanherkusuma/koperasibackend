package repository

import (
	"gorm.io/gorm"
	"koperasi_gerai/internal/models"
)

type LogRepository interface {
	SaveLog(log *models.AdminLogPermission) error
}

type logRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) LogRepository {
	return &logRepository{db}
}

func (r *logRepository) SaveLog(log *models.AdminLogPermission) error {
	return r.db.Create(log).Error
}
