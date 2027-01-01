package application_test

import (
	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
	"devegopers-svc-notifications/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var getRepository = tests.NewMockSpyRepository()

func TestGet_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	sut := application.NewGetService(&getRepository)
	model, err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.IsType(t, models.notification{}, model)
	assert.True(t, getRepository.GetHaveBeenCalled())
}

func TestGet_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewGetService(&getRepository)
	model, err := sut.Do(tests.NotValidId)

	assert.Empty(t, model)
	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, getRepository.GetHaveBeenCalled())
}
