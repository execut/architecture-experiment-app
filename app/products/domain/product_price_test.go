package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func testPrice(price uint64) domain.ProductPrice {
	p, err := domain.NewProductPrice(price)
	if err != nil {
		panic(err)
	}

	return p
}

func TestNewProductPrice(t *testing.T) {
	t.Run("when_price_provided_then_stored", func(t *testing.T) {
		t.Parallel()

		price, err := domain.NewProductPrice(250)

		require.NoError(t, err)
		require.Equal(t, uint64(250), price.Value())
	})

	t.Run("when_zero_price_then_zero", func(t *testing.T) {
		t.Parallel()

		price, err := domain.NewProductPrice(0)

		require.NoError(t, err)
		require.Equal(t, uint64(0), price.Value())
	})

	t.Run("when_price_exceeds_max_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewProductPrice(10_000_001)

		require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
	})
}
