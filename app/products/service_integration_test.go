package products_test

import (
    "context"
    "testing"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testProductName,
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            UserID: userID,
            Name:   testProductName,
            Status: contract.ProductStatusPending,
        }, product)
    })
}

func TestGetProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    _, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestCreateProductAlreadyExists(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}
