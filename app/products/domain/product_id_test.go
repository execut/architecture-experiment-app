package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductID(t *testing.T) {
    t.Parallel()

    t.Run("when_valid_uuid_then_created", func(t *testing.T) {
        t.Parallel()

        value := uuid.NewString()

        productID, err := domain.NewProductID(value)

        require.NoError(t, err)
        require.Equal(t, value, productID.String())
    })

    t.Run("when_invalid_uuid_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProductID("not-a-uuid")

        require.ErrorIs(t, err, domain.ErrInvalidProductID)
    })
}
