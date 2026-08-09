package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestNewProductDescription(t *testing.T) {
	t.Run("when_description_provided_then_stored", func(t *testing.T) {
		t.Parallel()

		description := domain.NewProductDescription("  Fresh beans  ")

		require.Equal(t, "Fresh beans", description.Value())
	})

	t.Run("when_empty_description_then_empty", func(t *testing.T) {
		t.Parallel()

		description := domain.NewProductDescription("")

		require.Equal(t, "", description.Value())
	})
}
