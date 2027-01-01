package application

import (
	"devegopers-svc-notifications/internal/domain/contracts"
	"devegopers-svc-notifications/internal/domain/types"
	"errors"
	"strings"
)

type UpdateService struct {
	repository contracts.Persistence
}

func NewUpdateService(repository contracts.Persistence) UpdateService {
	return UpdateService{
		repository: repository,
	}
}

func (s UpdateService) Do(id, slug, description, tags string) error {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return err
	}
	model, err := s.repository.Get(validId)
	if err != nil {
		return err
	}

	var errs []error = []error{}

	validSlug, err := types.NewSlug(slug)
	if err != nil {
		errs = append(errs, err)
	}

	validDescription, err := types.NewDescription(description)
	if err != nil {
		errs = append(errs, err)
	}

	validTags, err := types.NewTags(tags)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		var errStrings []string
		for _, err := range errs {
			errStrings = append(errStrings, err.Error())
		}
		return errors.New(strings.Join(errStrings, ","))

	}

	model.Description = validDescription.Value()
	model.Slug = validSlug.Value()
	model.Tags = validTags.Value()

	err = s.repository.Update(model)
	if err != nil {
		return err
	}

	return nil
}
