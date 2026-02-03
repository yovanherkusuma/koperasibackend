package repository

import (
	"database/sql"
	"koperasi_gerai/internal/models"
	"time"
)

type LogRepository interface {
	SaveLog(log *models.AdminLogPermission) error
}

type logRepository struct {
	db *sql.DB
}

func NewLogRepository(db *sql.DB) LogRepository {
	return &logRepository{db}
}

func (r *logRepository) SaveLog(log *models.AdminLogPermission) error {
	// 1. Handle Timestamp Manual
	// Karena 'autoCreateTime' GORM tidak jalan di raw sql
	log.CreatedAt = time.Now()

	// 2. Tulis Query INSERT
	// Pastikan nama tabel sesuai dengan yang ada di database (biasanya admin_log_permissions)
	query := `
        INSERT INTO admin_log_permissions (
            admin_id, google_uid, name, role, 
            hit_method, hit_endpoint, ip, 
            description_permission, created_at
        ) 
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `

	// 3. Eksekusi Query
	// Urutan parameter tanda tanya (?) harus sesuai dengan urutan kolom di atas
	res, err := r.db.Exec(query,
		log.AdminID,
		log.GoogleUID,
		log.Name,
		log.Role,
		log.HitMethod,
		log.HitEndpoint,
		log.IP,
		log.DescriptionPermission,
		log.CreatedAt,
	)

	if err != nil {
		return err
	}

	// 4. Update ID di Struct (Opsional, tapi bagus agar struct tetap up-to-date)
	id, err := res.LastInsertId()
	if err == nil {
		log.ID = id
	}

	return nil
}
