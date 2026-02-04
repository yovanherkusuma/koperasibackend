package repository

import (
	"context"
	"database/sql"
)

type AdminDeviceTokenRepository interface {
	Upsert(ctx context.Context, adminID int64, token string) error
}

type adminDeviceTokenRepository struct {
	db *sql.DB
}

func NewAdminDeviceTokenRepository(db *sql.DB) AdminDeviceTokenRepository {
	return &adminDeviceTokenRepository{db: db}
}

func (r *adminDeviceTokenRepository) Upsert(
	ctx context.Context,
	adminID int64,
	token string,
) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO admin_device_tokens (admin_id, fcm_token)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE
			fcm_token = VALUES(fcm_token),
			updated_at = NOW()
	`, adminID, token)

	return err
}
