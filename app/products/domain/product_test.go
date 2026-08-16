package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"
    testhelper "architecture-bricks/app/products/tests_common"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName(testhelper.TestProductName)
    require.NoError(t, err)

    product := domain.NewProduct(id)

    t.Run("create", func(t *testing.T) {
        product.Create(userID, name)

        require.Equal(t, id, product.ID())
        require.Equal(t, userID, product.UserID())
        require.Equal(t, name, product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, 1, product.Version().Value())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("clean_events", func(t *testing.T) {
        product.CleanEventList()

        require.Empty(t, product.EventList())
    })
}
