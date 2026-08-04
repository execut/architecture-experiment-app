package domain

import "errors"

var (
    ErrInvalidProductID     = errors.New("invalid product id")
    ErrInvalidUserID        = errors.New("invalid user id")
    ErrProductNameRequired  = errors.New("product name is required")
    ErrProductAlreadyExists = errors.New("product already exists")
    ErrProductNotFound      = errors.New("product not found")
)
