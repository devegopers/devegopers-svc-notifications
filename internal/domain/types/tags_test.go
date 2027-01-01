package types_test

import (
	"devegopers-svc-notifications/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTags_ItShouldCreateAResourceOnValidValue(t *testing.T) {
	value := "tag1,tag2"

	sut, err := types.NewTags(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Tags{}, sut)
}

func TestTags_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := "1,2"

	sut, err := types.NewTags(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidTags, err)
}
