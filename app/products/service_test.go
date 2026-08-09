package products_test

import (
    "context"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func TestServiceLifecycle(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    t.Run("create", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Coffee",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })
}

func TestGetProductNotFound(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)

    _, err := service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestCreateProductAlreadyExists(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func newTestService(t *testing.T, ctx context.Context) contract.Application {
    t.Helper()

    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    return service
}

// TestServiceSmokeStubMethods — smoke-тесты ещё не реализованных (stub) методов.
// После реализации метода его вызов из этого теста удаляется.
func TestServiceSmokeStubMethods(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()

    t.Run("update_product", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("update_product_price", func(t *testing.T) {
        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("update_product_quantity", func(t *testing.T) {
        err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("approve_product", func(t *testing.T) {
        err := service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("reject_product", func(t *testing.T) {
        err := service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("delete_product", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("restore_product", func(t *testing.T) {
        err := service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("block_product", func(t *testing.T) {
        err := service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("unblock_product", func(t *testing.T) {
        err := service.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID})
        require.NoError(t, err)
    })

    t.Run("pending_products", func(t *testing.T) {
        products, err := service.PendingProducts(ctx, contract.PendingProducts{})
        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("rejected_products", func(t *testing.T) {
        products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("list_products", func(t *testing.T) {
        products, err := service.ListProducts(ctx, contract.ListProducts{})
        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("search_products", func(t *testing.T) {
        products, err := service.SearchProducts(ctx, contract.SearchProducts{})
        require.NoError(t, err)
        require.Nil(t, products)
    })

    t.Run("product_history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Nil(t, history)
    })

    t.Run("moderation_statistics", func(t *testing.T) {
        stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{})
        require.NoError(t, err)
        require.Zero(t, stats)
    })
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, app.DatabaseURL)
        require.NoError(t, err)
        defer func() {
            require.NoError(t, conn.Close(ctx))
        }()

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)

        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })
}
