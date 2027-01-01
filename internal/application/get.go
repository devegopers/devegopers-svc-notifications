package application

import (
	"devegopers-svc-notifications/internal/domain/contracts"
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
)

type GetService struct {
	repository contracts.Persistence
}

func NewGetService(repository contracts.Persistence) GetService {
	return GetService{
		repository: repository,
	}
}

func (s GetService) Do(id string) (models.Notification, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.Notification{}, err
	}

	return s.repository.Get(validId)
}
