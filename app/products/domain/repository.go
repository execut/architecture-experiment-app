package domain

import (
	"context"
	"errors"
)

var ErrProductAlreadyExists = errors.New("product already exists")
var ErrProductNotFound = errors.New("product not found")
var ErrProductAlreadyChanged = errors.New("product already changed by other request")

type Repository interface {
	Create(ctx context.Context, product *Product) error
	Load(ctx context.Context, id ProductID) (*Product, error)
	Save(ctx context.Context, product *Product) error
}
