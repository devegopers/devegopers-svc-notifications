package application

import (
	"devegopers-svc-notifications/internal/domain/contracts"
	"devegopers-svc-notifications/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
}

func NewListService(repository contracts.Persistence) ListService {
	return ListService{
		repository: repository,
	}
}

func (s ListService) Do() ([]models.notification, error) {
	return s.repository.List()
}
