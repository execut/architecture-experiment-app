package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"
    testhelper "architecture-bricks/app/products/tests_common"

    "github.com/stretchr/testify/require"
)

func TestProductName(t *testing.T) {
    t.Parallel()

    t.Run("when_non_empty_then_created", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName(testhelper.TestProductName)

        require.NoError(t, err)
        require.Equal(t, testhelper.TestProductName, name.Value())
    })

    t.Run("when_empty_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProductName("")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })

    t.Run("when_only_spaces_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProductName("   ")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })

    t.Run("when_extra_outer_spaces_then_normalized", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("  Coffee  ")

        require.NoError(t, err)
        require.Equal(t, "Coffee", name.Value())
    })

    t.Run("when_extra_inner_spaces_then_normalized", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("  Green   Tea  ")

        require.NoError(t, err)
        require.Equal(t, "Green Tea", name.Value())
    })

    t.Run("when_too_long_then_error", func(t *testing.T) {
        t.Parallel()

        longName := "A" + string(make([]byte, 200))

        _, err := domain.NewProductName(longName)

        require.ErrorIs(t, err, domain.ErrProductNameTooLong)
    })

    t.Run("when_invalid_chars_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProductName("Coffee@#$")

        require.ErrorIs(t, err, domain.ErrProductNameInvalidChars)
    })
}
