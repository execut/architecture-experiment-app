package domain

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidProductID = errors.New("invalid product id")

// ProductID — VO идентификатора товара.
type ProductID struct {
	value string
}

func NewProductID(value string) (ProductID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ProductID{}, ErrInvalidProductID
	}

	return ProductID{value: id.String()}, nil
}

func (id ProductID) String() string {
	return id.value
}
