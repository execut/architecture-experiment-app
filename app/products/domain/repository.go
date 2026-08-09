package domain

import "context"

type Repository interface {
	Load(ctx context.Context, product *Product) error
	Save(ctx context.Context, product *Product) error
}
