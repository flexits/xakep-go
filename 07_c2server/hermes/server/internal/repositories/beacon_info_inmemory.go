package repositories

import (
	"errors"
	"hermes/server/internal/models"
	"sync"
)

type BeaconInfoInmemoryRepo struct {
	storage map[uint16]models.BeaconInfo
	mu      sync.RWMutex
	nextId  uint64
}

func NewBeaconInfoInmemoryRepo() *BeaconInfoInmemoryRepo {
	return &BeaconInfoInmemoryRepo{
		storage: make(map[uint16]models.BeaconInfo),
		nextId:  1,
	}
}

func (r *BeaconInfoInmemoryRepo) GetAll() ([]*models.BeaconInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	length := len(r.storage)
	result := make([]*models.BeaconInfo, 0, length)
	if length > 0 {
		for _, v := range r.storage {
			result = append(result, &v)
		}
	}
	return result, nil
}

func (r *BeaconInfoInmemoryRepo) CreateOrUpdateByBeaconId(m *models.BeaconInfo) error {
	if m == nil {
		return errors.New("attempted to process Nil record")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.storage[m.BeaconId]
	if ok {
		m.Id = existing.Id
	} else {
		m.Id = r.nextId
		r.nextId++
	}
	r.storage[m.BeaconId] = *m
	return nil
}
