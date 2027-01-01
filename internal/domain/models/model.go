package models

import (
	"devegopers-svc-notifications/internal/domain/types"
	"time"
)

type notification struct {
	Id          string
	Slug        string
	Description string
	Tags        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func Newnotification(id, slug, description, tags string, createdAt, updatedAt time.Time) (notification, []error) {
	var errs []error = []error{}

	validId, err := types.NewIdFromString(id)
	if err != nil {
		errs = append(errs, err)
	}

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
		return notification{}, errs
	}

	return notification{
		Id:          validId.Value(),
		Slug:        validSlug.Value(),
		Description: validDescription.Value(),
		Tags:        validTags.Value(),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}
