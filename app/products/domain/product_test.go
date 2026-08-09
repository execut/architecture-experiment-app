package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    t.Run("create", func(t *testing.T) {
        err := product.Create(userID, "Coffee")
        require.NoError(t, err)
        require.Equal(t, id, product.ID())
        require.Equal(t, userID, product.UserID())
        require.Equal(t, "Coffee", product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, int64(1), product.Version())
        require.Len(t, product.EventList(), 1)
    })
}

func TestProductCreateWhenNameEmptyThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "")

    require.ErrorIs(t, err, domain.ErrProductNameRequired)
    require.Empty(t, product.EventList())
}
