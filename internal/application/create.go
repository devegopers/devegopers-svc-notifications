package application

import (
	"devegopers-svc-notifications/internal/domain/contracts"
	"devegopers-svc-notifications/internal/domain/models"
	"errors"
	"strings"
	"time"
)

type CreateService struct {
	repository contracts.Persistence
}

func NewCreateService(repository contracts.Persistence) CreateService {
	return CreateService{
		repository: repository,
	}
}

func (s CreateService) Do(id, slug, description, tags string) error {
	model, errs := models.Newnotification(id, slug, description, tags, time.Now(), time.Now())
	if len(errs) > 0 {
		var errStrings []string
		for _, err := range errs {
			errStrings = append(errStrings, err.Error())
		}
		return errors.New(strings.Join(errStrings, ","))
	}

	err := s.repository.Create(model)
	if err != nil {
		return err
	}

	return nil
}
