package products

import (
	"context"

	"architecture-bricks/app/registry"
	"architecture-bricks/contract"
)

func init() {
	registry.RegisterApplicationConstructor("v1_stub", func(ctx context.Context) (contract.Application, error) {
		return NewService(ctx)
	})
}
