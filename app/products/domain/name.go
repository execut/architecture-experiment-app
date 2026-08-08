package domain

import (
	"errors"
	"strings"
)

var ErrProductNameRequired = errors.New("product name is required")

// Name — VO названия товара.
type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	if strings.TrimSpace(value) == "" {
		return Name{}, ErrProductNameRequired
	}

	return Name{value: value}, nil
}

func (n Name) String() string {
	return n.value
}
