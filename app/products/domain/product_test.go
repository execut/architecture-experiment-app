package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

// TestProductLifecycle — live-тест жизненного цикла агрегата Product.
func TestProductLifecycle(t *testing.T) {
    id := uuid.NewString()
    userID := uuid.NewString()

    product, err := domain.NewProduct(id)
    require.NoError(t, err)

    t.Run("create", func(t *testing.T) {
        err := product.Create(userID, "Coffee")

        require.NoError(t, err)
        require.Equal(t, id, product.ID())
        require.Equal(t, userID, product.UserID())
        require.Equal(t, "Coffee", product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, int64(1), product.Version())
    })
}

func TestNewProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_id_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProduct("not-a-uuid")

        require.ErrorIs(t, err, domain.ErrInvalidProductID)
    })

    t.Run("when_valid_id_then_success", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())

        require.NoError(t, err)
        require.NotNil(t, product)
    })
}

func TestProductCreate(t *testing.T) {
    t.Parallel()

    id := uuid.NewString()

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(id)
        require.NoError(t, err)

        err = product.Create("not-a-uuid", "Coffee")

        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(id)
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}

func TestProductEventList(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee")
    require.NoError(t, err)

    require.Len(t, product.EventList(), 1)

    product.CleanEventList()

    require.Empty(t, product.EventList())
}
