package domain

import (
    "errors"

    "github.com/google/uuid"
)

var (
    ErrInvalidProductID     = errors.New("invalid product id")
    ErrInvalidUserID        = errors.New("invalid user id")
    ErrProductNameRequired  = errors.New("product name is required")
    ErrProductAlreadyExists = errors.New("product already exists")
    ErrProductNotFound      = errors.New("product not found")
)

type ProductStatus string

const (
    ProductStatusPending ProductStatus = "pending"
)

type Product struct {
    ID      string
    UserID  string
    Name    string
    Status  ProductStatus
    Version int
}

func NewProduct(id, userID, name string) (*Product, error) {
    if _, err := uuid.Parse(id); err != nil {
        return nil, ErrInvalidProductID
    }

    if _, err := uuid.Parse(userID); err != nil {
        return nil, ErrInvalidUserID
    }

    if name == "" {
        return nil, ErrProductNameRequired
    }

    return &Product{
        ID:      id,
        UserID:  userID,
        Name:    name,
        Status:  ProductStatusPending,
        Version: 1,
    }, nil
}
