package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products/tests_common"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func testApplication(t *testing.T, ctx context.Context) contract.Application {
    t.Helper()

    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    return application
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)
    defer func() { _ = conn.Close(ctx) }()

    _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func TestProductLifecycle(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testhelper.TestProductName,
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   testhelper.TestProductName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })
}

func TestProductCreateAlreadyExists(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestProductGetNotFound(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()

    _, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}
