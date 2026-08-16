package products_test

import (
	"context"
	"testing"

	"architecture-bricks/app"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

const databaseURL = "postgres://postgres@localhost:15433/products?sslmode=disable"

// TestServiceLifecycle — обязательный integration-live-тест жизненного цикла через контракт.
func TestServiceLifecycle(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	t.Run("create", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})

		require.NoError(t, err)
	})

	t.Run("get", func(t *testing.T) {
		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:     productID,
			Name:   "Coffee",
			UserID: userID,
			Status: contract.ProductStatusPending,
		}, product)
	})
}

func TestCreateProduct_when_already_exists_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})

	require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestGetProduct_when_not_found_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	_, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

// TestStubMethods — smoke-тест не реализованных (stub) методов.
func TestStubMethods(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	id := uuid.NewString()
	userID := uuid.NewString()

	require.NoError(t, application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: id, UserID: userID}))
	require.NoError(t, application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: id, UserID: userID}))
	require.NoError(t, application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: id, UserID: userID}))
	require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: id}))
	require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{ProductID: id}))
	require.NoError(t, application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: id}))
	require.NoError(t, application.RestoreProduct(ctx, contract.RestoreProduct{ProductID: id}))
	require.NoError(t, application.BlockProduct(ctx, contract.BlockProduct{ProductID: id}))
	require.NoError(t, application.UnblockProduct(ctx, contract.UnblockProduct{ProductID: id}))

	_, err = application.PendingProducts(ctx, contract.PendingProducts{})
	require.NoError(t, err)

	_, err = application.RejectedProducts(ctx, contract.RejectedProducts{})
	require.NoError(t, err)

	_, err = application.ListProducts(ctx, contract.ListProducts{})
	require.NoError(t, err)

	_, err = application.SearchProducts(ctx, contract.SearchProducts{})
	require.NoError(t, err)

	_, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: id})
	require.NoError(t, err)

	_, err = application.ModerationStatistics(ctx, contract.ModerationStatistics{})
	require.NoError(t, err)
}
