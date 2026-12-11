package services

import (
	"errors"
	"hermes/server/internal/models"
	repoModels "hermes/server/internal/models"
	sharedModels "hermes/shared/models"
	"time"
)

type BeaconInfoRepository interface {
	GetAll() ([]*models.BeaconInfo, error)
	CreateOrUpdateByBeaconId(*models.BeaconInfo) error
}

type BeaconInfoService struct {
	repo BeaconInfoRepository
}

func NewBeaconInfoService(repo BeaconInfoRepository) *BeaconInfoService {
	return &BeaconInfoService{
		repo: repo,
	}
}

func (s *BeaconInfoService) GetAll() ([]*repoModels.BeaconInfo, error) {
	return s.repo.GetAll()
}

func (s *BeaconInfoService) RecordRequest(b *sharedModels.BeaconRequest, t time.Time) error {
	if b == nil {
		return errors.New("attempted to save Nil record")
	}
	if b.Id == 0 {
		return errors.New("Beacon ID must be > 0")
	}
	beaconInfo := &models.BeaconInfo{
		BeaconId:    b.Id,
		LastPayload: b.Payload,
		LastSeen:    t,
	}
	return s.repo.CreateOrUpdateByBeaconId(beaconInfo)
}
