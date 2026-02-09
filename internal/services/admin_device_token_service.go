package services

import (
	"context"
	"koperasi_gerai/internal/repository"
)

type AdminDeviceTokenService interface {
	Save(ctx context.Context, adminID int64, token string) error
}

type adminDeviceTokenService struct {
	repo repository.AdminDeviceTokenRepository
}

func NewAdminDeviceTokenService(
	repo repository.AdminDeviceTokenRepository,
) AdminDeviceTokenService {
	return &adminDeviceTokenService{repo: repo}
}

func (s *adminDeviceTokenService) Save(
	ctx context.Context,
	adminID int64,
	token string,
) error {
	return s.repo.Upsert(ctx, adminID, token)
}
