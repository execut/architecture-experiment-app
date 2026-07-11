package contract

import "context"

type Application interface {
	CreateProduct(ctx context.Context, params CreateProduct) error
	UpdateProduct(ctx context.Context, params UpdateProduct) error
	UpdateProductPrice(ctx context.Context, params UpdateProductPrice) error
	UpdateProductQuantity(ctx context.Context, params UpdateProductQuantity) error
	ApproveProduct(ctx context.Context, params ApproveProduct) error
	RejectProduct(ctx context.Context, params RejectProduct) error
	GetProduct(ctx context.Context, params GetProduct) (Product, error)
	PendingProducts(ctx context.Context, params PendingProducts) ([]Product, error)
	RejectedProducts(ctx context.Context, params RejectedProducts) ([]Product, error)
	ListProducts(ctx context.Context, params ListProducts) ([]Product, error)
	SearchProducts(ctx context.Context, params SearchProducts) ([]Product, error)
	ProductHistory(ctx context.Context, params ProductHistory) ([]ProductHistoryRow, error)
	DeleteProduct(ctx context.Context, params DeleteProduct) error
	RestoreProduct(ctx context.Context, params RestoreProduct) error
	BlockProduct(ctx context.Context, params BlockProduct) error
	UnblockProduct(ctx context.Context, params UnblockProduct) error
	ModerationStatistics(ctx context.Context, params ModerationStatistics) (ModerationStats, error)
}
