package products_test

import (
    "context"
    "sync"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

const testProductName = "Coffee"

func newTestService(t *testing.T, ctx context.Context) *products.Service {
    t.Helper()

    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    return service
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)
    defer func() {
        require.NoError(t, conn.Close(ctx))
    }()

    _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func TestServiceCreateProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_uuid_and_name_then_success", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testProductName,
        })

        require.NoError(t, err)
    })

    t.Run("when_create_product_with_invalid_id_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: "not-a-uuid",
            UserID:    userID,
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_create_product_with_invalid_user_id_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_create_product_with_empty_name_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_create_existing_product_then_already_exists", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Another",
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })
}

func TestServiceCreateProductConcurrent(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    const goroutines = 10
    var wg sync.WaitGroup
    var mu sync.Mutex
    successCount := 0
    alreadyExistsCount := 0

    for range goroutines {
        wg.Add(1)
        go func() {
            defer wg.Done()

            err := service.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      testProductName,
            })

            mu.Lock()
            switch {
            case err == nil:
                successCount++
            case assert.ErrorIs(t, err, contract.ErrProductAlreadyExists):
                alreadyExistsCount++
            }
            mu.Unlock()
        }()
    }

    wg.Wait()

    assert.Equal(t, 1, successCount)
    assert.Equal(t, goroutines-1, alreadyExistsCount)
}

func TestServiceGetProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_get_product_by_uuid_then_parameters_returned", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   testProductName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("when_get_missing_product_then_not_found", func(t *testing.T) {
        _, err := service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceStubMethods(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)

    t.Run("when_call_stub_methods_then_no_error", func(t *testing.T) {
        require.NoError(t, service.UpdateProduct(ctx, contract.UpdateProduct{}))
        require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{}))
        require.NoError(t, service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{}))
        require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{}))
        require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{}))
        require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{}))
        require.NoError(t, service.RestoreProduct(ctx, contract.RestoreProduct{}))
        require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{}))
        require.NoError(t, service.UnblockProduct(ctx, contract.UnblockProduct{}))

        pending, err := service.PendingProducts(ctx, contract.PendingProducts{})
        require.NoError(t, err)
        require.Nil(t, pending)

        rejected, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
        require.NoError(t, err)
        require.Nil(t, rejected)

        list, err := service.ListProducts(ctx, contract.ListProducts{})
        require.NoError(t, err)
        require.Nil(t, list)

        search, err := service.SearchProducts(ctx, contract.SearchProducts{})
        require.NoError(t, err)
        require.Nil(t, search)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{})
        require.NoError(t, err)
        require.Nil(t, history)

        stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{})
        require.NoError(t, err)
        require.Equal(t, contract.ModerationStats{}, stats)
    })
}
