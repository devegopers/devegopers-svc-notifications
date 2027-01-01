package types

import (
	"errors"
	"net/mail"
	"strings"
)

var (
	ErrInvalidTarget = errors.New("Target must be an email")
)

type Target struct {
	value string
}

func NewTarget(value string) (Target, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Address != normalized {
		return Target{}, ErrInvalidTarget
	}

	return Target{value: normalized}, nil
}

func (s Target) Value() string {
	return s.value
}
