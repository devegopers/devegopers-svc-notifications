package application_test

import (
	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/types"
	"devegopers-svc-notifications/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var deleteRepository = tests.NewMockSpyRepository()

func TestDelete_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	sut := application.NewDeleteService(&deleteRepository)
	err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.True(t, deleteRepository.DeleteHaveBeenCalled())
}

func TestDelete_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewDeleteService(&deleteRepository)
	err := sut.Do(tests.NotValidId)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, deleteRepository.DeleteHaveBeenCalled())
}
