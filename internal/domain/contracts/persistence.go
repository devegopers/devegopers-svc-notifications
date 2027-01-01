package contracts

import (
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
)

type Persistence interface {
	Create(model models.Notification) error
	Update(model models.Notification) error
	Delete(id types.Id) error
	Get(id types.Id) (models.Notification, error)
	List() ([]models.Notification, error)
}
