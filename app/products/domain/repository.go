package domain

import "context"

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	FindByID(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	SaveEvent(ctx context.Context, productID string, event *Event) error
	ListEvents(ctx context.Context, productID string) ([]*Event, error)
}
