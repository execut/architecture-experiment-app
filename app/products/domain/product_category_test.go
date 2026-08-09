package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestNewProductCategory(t *testing.T) {
	t.Run("when_category_provided_then_stored", func(t *testing.T) {
		t.Parallel()

		category := domain.NewProductCategory("  drinks  ")

		require.Equal(t, "drinks", category.Value())
	})

	t.Run("when_empty_category_then_empty", func(t *testing.T) {
		t.Parallel()

		category := domain.NewProductCategory("  ")

		require.Equal(t, "", category.Value())
	})
}
