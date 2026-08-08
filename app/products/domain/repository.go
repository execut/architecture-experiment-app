package domain

import (
	"context"
	"errors"
)

var ErrProductAlreadyExists = errors.New("product already exists")
var ErrProductNotFound = errors.New("product not found")

type Repository interface {
	Create(ctx context.Context, product *Product) error
	Load(ctx context.Context, id ProductID) (*Product, error)
}
