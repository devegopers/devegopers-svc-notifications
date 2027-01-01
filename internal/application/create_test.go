package application_test

import (
	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/types"
	"devegopers-svc-notifications/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var createRepository = tests.NewMockSpyRepository()

func TestCreate_ItShouldCreateAResourceOnValidValues(t *testing.T) {

	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.NotValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidSlug(t *testing.T) {
	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.ValidId, tests.NotValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidSlug.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	sut := application.NewCreateService(&createRepository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}
