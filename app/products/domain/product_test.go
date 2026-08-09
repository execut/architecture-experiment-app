package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    productID, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    var product *domain.Product

    t.Run("create", func(t *testing.T) {
        product, err = domain.NewProduct(productID, userID, "Coffee")

        require.NoError(t, err)
        require.Equal(t, productID.String(), product.ID().String())
        require.Equal(t, userID.String(), product.UserID().String())
        require.Equal(t, "Coffee", product.Name())
        require.Equal(t, 0, product.Version())
    })
}

func TestNewProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_name_empty_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        _, err = domain.NewProduct(productID, userID, "")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}
