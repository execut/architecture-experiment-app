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
}
