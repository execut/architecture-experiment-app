package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Run("when_create_then_product_created", func(t *testing.T) {
        product, err := domain.NewProduct(productID, userID, "Coffee")

        require.NoError(t, err)
        require.Equal(t, productID, product.ID)
        require.Equal(t, userID, product.UserID)
        require.Equal(t, "Coffee", product.Name)
        require.Equal(t, domain.ProductStatusPending, product.Status)
        require.Equal(t, 1, product.Version)
    })
}

func TestProductNewProductErrors(t *testing.T) {
    t.Parallel()

    validID := uuid.NewString()
    validUserID := uuid.NewString()

    t.Run("when_invalid_product_id_then_invalid_product_id_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct("not-a-uuid", validUserID, "Coffee")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_invalid_user_id_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, "not-a-uuid", "Coffee")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_product_name_required_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, validUserID, "")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}
