package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestNewProductPrice(t *testing.T) {
	t.Run("when_price_provided_then_stored", func(t *testing.T) {
		t.Parallel()

		price := domain.NewProductPrice(250)

		require.Equal(t, uint64(250), price.Value())
	})

	t.Run("when_zero_price_then_zero", func(t *testing.T) {
		t.Parallel()

		price := domain.NewProductPrice(0)

		require.Equal(t, uint64(0), price.Value())
	})
}
