package products_test

import (
	"context"
	"testing"

	"architecture-bricks/app"
	"architecture-bricks/app/products"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestServiceProductLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, t, productID)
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

	t.Run("create_duplicate", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Another",
		})
		require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
	})
}

func TestServiceGetProductWhenNotFoundThenError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	application, err := products.NewService(ctx, app.DatabaseURL)
	require.NoError(t, err)

	_, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})
	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func cleanupProduct(ctx context.Context, t *testing.T, productID string) {
	t.Helper()

	pool, err := pgxpool.New(ctx, app.DatabaseURL)
	require.NoError(t, err)
	defer pool.Close()

	_, err = pool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	require.NoError(t, err)
}
