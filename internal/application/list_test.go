package application_test

import (
	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Notification{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
