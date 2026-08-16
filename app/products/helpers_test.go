package products_test

import (
    "context"
    "testing"
    "time"

    "architecture-bricks/app"
    "architecture-bricks/contract"

    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

const testProductName = "Coffee"
const testUpdatedName = "Tea"
const testCategory = "Drinks"
const testOtherCategory = "Food"
const testPrice = uint64(1500)
const testQuantity = uint64(100)
const testUpdatedPrice = uint64(2500)
const testUpdatedQuantity = uint64(50)
const testLowStockThreshold = uint64(10)
const testDescription = "Freshly brewed coffee beans"

func newTestApplication(t testing.TB, ctx context.Context) contract.Application {
    t.Helper()

    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    return application
}

func waitDB(t testing.TB, ctx context.Context) {
    t.Helper()

    waitCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    var err error
    for {
        var conn *pgx.Conn
        conn, err = pgx.Connect(waitCtx, app.DatabaseURL)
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

func cleanupProduct(t testing.TB, ctx context.Context, productID string) {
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
