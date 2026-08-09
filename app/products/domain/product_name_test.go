package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/stretchr/testify/require"
)

func TestNewProductName(t *testing.T) {
	t.Run("when_valid_name_then_created_and_trimmed", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewProductName("  Coffee  ")

		require.NoError(t, err)
		require.Equal(t, "Coffee", name.Value())
	})

	t.Run("when_multiple_inner_spaces_then_collapsed", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewProductName("  Green   Tea  ")

		require.NoError(t, err)
		require.Equal(t, "Green Tea", name.Value())
	})

	t.Run("when_empty_name_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewProductName("  ")

		require.ErrorIs(t, err, domain.ErrProductNameRequired)
	})

	t.Run("when_name_too_long_then_error", func(t *testing.T) {
		t.Parallel()

		name := "A" + string(make([]byte, 200))

		_, err := domain.NewProductName(name)

		require.ErrorIs(t, err, domain.ErrProductNameTooLong)
	})

	t.Run("when_name_has_special_chars_then_error", func(t *testing.T) {
		t.Parallel()

		_, err := domain.NewProductName("Coffee@!")

		require.ErrorIs(t, err, domain.ErrProductNameInvalidChars)
	})
}
