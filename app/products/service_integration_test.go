package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    testhelper "architecture-bricks/app/products/tests_common"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func cleanupProduct(t *testing.T, ctx context.Context, databaseURL, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, databaseURL)
    require.NoError(t, err)
    defer conn.Close(ctx)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func TestServiceCreateProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testhelper.TestProductName,
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   testhelper.TestProductName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })
}

func TestServiceCreateProduct_WhenProductAlreadyExists_ThenErrProductAlreadyExists(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Another",
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestServiceGetProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    _, err = service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}
