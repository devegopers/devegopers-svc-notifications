package contracts

import (
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
)

type Persistence interface {
	Create(model models.notification) error
	Update(model models.notification) error
	Delete(id types.Id) error
	Get(id types.Id) (models.notification, error)
	List() ([]models.notification, error)
}
