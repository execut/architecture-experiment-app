package domain

import (
	"context"
	"errors"
)

var ErrProductAlreadyExists = errors.New("product already exists")

type Repository interface {
	Create(ctx context.Context, product *Product) error
}
