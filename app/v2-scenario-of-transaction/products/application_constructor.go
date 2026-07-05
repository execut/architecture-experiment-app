package products

import (
    "context"

    "architecture-bricks/app/registry"
    "architecture-bricks/contract"
)

func init() {
    registry.RegisterApplicationConstructor("v2_scenario_of_transaction", func(ctx context.Context) (contract.Application, error) {
        return NewService(ctx)
    })
}
