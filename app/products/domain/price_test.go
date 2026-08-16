package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/stretchr/testify/require"
)

func TestProductPriceExceeded(t *testing.T) {
    t.Parallel()

    t.Run("when_price_exceeds_max_then_error", func(t *testing.T) {
        t.Parallel()

        id, err := domain.NewProductID("11111111-1111-1111-1111-111111111111")
        require.NoError(t, err)

        userID, err := domain.NewUserID("22222222-2222-2222-2222-222222222222")
        require.NoError(t, err)

        name, err := domain.NewProductName("PriceCap")
        require.NoError(t, err)

        product := domain.NewProduct(id)

        err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(10_000_001), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")

        require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
    })
}
