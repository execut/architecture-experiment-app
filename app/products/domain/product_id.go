package domain

import "github.com/google/uuid"

type ProductID struct {
    value uuid.UUID
}

func NewProductID(value string) (ProductID, error) {
    parsed, err := uuid.Parse(value)
    if err != nil {
        return ProductID{}, ErrInvalidProductID
    }

    return ProductID{value: parsed}, nil
}

func (p ProductID) Value() uuid.UUID {
    return p.value
}

func (p ProductID) String() string {
    return p.value.String()
}
