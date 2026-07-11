package app

import (
	"context"

	"architecture-bricks/app/products"
	"architecture-bricks/contract"
)

var DatabaseURL string = "postgres://postgres@localhost:15433/products?sslmode=disable"

func NewApplication(ctx context.Context) (contract.Application, error) {
	return products.NewService(ctx, DatabaseURL)
}
