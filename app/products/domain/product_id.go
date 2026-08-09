package domain

import (
    "errors"

    "github.com/google/uuid"
)

var ErrInvalidProductID = errors.New("invalid product id")

// ProductID — объект-значение идентификатора товара.
type ProductID struct {
    value string
}

func NewProductID(value string) (ProductID, error) {
    if _, err := uuid.Parse(value); err != nil {
        return ProductID{}, ErrInvalidProductID
    }

    return ProductID{value: value}, nil
}

func (id ProductID) String() string {
    return id.value
}
