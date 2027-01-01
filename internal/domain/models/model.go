package models

import (
	"devegopers-svc-notifications/internal/domain/types"
	"time"
)

type Notification struct {
	Id        string
	Slug      string
	Target    string
	Tags      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewNotification(id, slug, target, tags string, createdAt, updatedAt time.Time) (Notification, []error) {
	var errs []error = []error{}

	validId, err := types.NewIdFromString(id)
	if err != nil {
		errs = append(errs, err)
	}

	validSlug, err := types.NewSlug(slug)
	if err != nil {
		errs = append(errs, err)
	}

	validTarget, err := types.NewTarget(target)
	if err != nil {
		errs = append(errs, err)
	}

	validTags, err := types.NewTags(tags)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Notification{}, errs
	}

	return Notification{
		Id:        validId.Value(),
		Slug:      validSlug.Value(),
		Target:    validTarget.Value(),
		Tags:      validTags.Value(),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}
