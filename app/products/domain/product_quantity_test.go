package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestNewProductQuantity(t *testing.T) {
	t.Run("when_quantity_provided_then_stored", func(t *testing.T) {
		t.Parallel()

		quantity := domain.NewProductQuantity(30)

		require.Equal(t, uint64(30), quantity.Value())
	})

	t.Run("when_zero_quantity_then_zero", func(t *testing.T) {
		t.Parallel()

		quantity := domain.NewProductQuantity(0)

		require.Equal(t, uint64(0), quantity.Value())
	})
}
