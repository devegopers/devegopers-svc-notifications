package types_test

import (
	"devegopers-svc-notifications/internal/domain/types"
	"devegopers-svc-notifications/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTarget_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	value := tests.ValidTarget

	sut, err := types.NewTarget(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Target{}, sut)
}

func TestTarget_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := tests.NotValidTarget

	sut, err := types.NewTarget(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidTarget, err)
}
