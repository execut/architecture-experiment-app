package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestName(t *testing.T) {
	t.Parallel()

	t.Run("when_non_empty_then_created", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Coffee")

		require.NoError(t, err)
		require.Equal(t, "Coffee", name.String())
	})

	t.Run("when_empty_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewName("")

		require.ErrorIs(t, err, domain.ErrProductNameRequired)
	})
}
