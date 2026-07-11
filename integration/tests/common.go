package integration

import (
	"context"
	"testing"
	"time"

	"architecture-bricks/app"
	"architecture-bricks/contract"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const (
	TestProductName        = "Coffee"
	TestProductNameCat     = "Кот"
	TestProductNameDog     = "Собака"
	TestProductCategory    = "Drinks"
	TestProductCategoryNew = "Food"
	TestProductPrice       = uint64(1500)
	TestProductQuantity    = uint64(100)
	TestLowStockThreshold  = uint64(10)
)

func NewTestApplication(t testing.TB, ctx context.Context) contract.Application {
	t.Helper()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	return application
}

func TestDatabaseURL(t testing.TB) string {
	t.Helper()

	return app.DatabaseURL
}

func CleanupProduct(t testing.TB, ctx context.Context, databaseURL string, productID string) {
	t.Helper()

	CleanupProducts(t, ctx, databaseURL, []string{productID})
}

func CleanupProducts(t testing.TB, ctx context.Context, databaseURL string, productIDList []string) {
	t.Helper()

	if len(productIDList) == 0 {
		return
	}

	conn, err := pgx.Connect(ctx, databaseURL)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, conn.Close(ctx))
	}()

	_, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, productIDList)
	require.NoError(t, err)

	_, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, productIDList)
	require.NoError(t, err)
}

func WaitDB(t testing.TB, ctx context.Context, databaseURL string) {
	t.Helper()

	waitCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var err error
	for {
		var conn *pgx.Conn
		conn, err = pgx.Connect(waitCtx, databaseURL)
		if err == nil {
			err = conn.Ping(waitCtx)
			closeErr := conn.Close(waitCtx)
			if err == nil && closeErr == nil {
				return
			}

			if err == nil {
				err = closeErr
			}
		}

		select {
		case <-waitCtx.Done():
			require.Failf(t, "wait db", "last error: %v", err)
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}
