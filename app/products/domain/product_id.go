package domain

import "github.com/google/uuid"

// ProductID — VO идентификатора товара.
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
