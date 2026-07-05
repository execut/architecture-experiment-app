package products

import (
    "context"

    "architecture-bricks/app/registry"
    "architecture-bricks/contract"
)

func init() {
    registry.RegisterApplicationConstructor("v3_ddd_light", func(ctx context.Context) (contract.Application, error) {
        return NewService(ctx)
    })
}
