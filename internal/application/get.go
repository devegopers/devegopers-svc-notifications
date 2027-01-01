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

func (s GetService) Do(id string) (models.notification, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.notification{}, err
	}

	return s.repository.Get(validId)
}
