package domain

import (
    "github.com/google/uuid"
)

type Product struct {
    ID      string
    UserID  string
    Name    string
    Version int
}

func NewProduct(id string, userID string, name string) (*Product, error) {
    if err := uuid.Validate(id); err != nil {
        return nil, ErrInvalidProductID
    }

    if err := uuid.Validate(userID); err != nil {
        return nil, ErrInvalidUserID
    }

    if name == "" {
        return nil, ErrProductNameRequired
    }

    return &Product{
        ID:      id,
        UserID:  userID,
        Name:    name,
        Version: 1,
    }, nil
}
