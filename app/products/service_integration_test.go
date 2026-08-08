package products

import (
    "context"
    "testing"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

const testDatabaseURL = "postgres://postgres@localhost:15433/products?sslmode=disable"

func TestService_CreateProduct_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    t.Run("when_create_product_then_product_persisted", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })
        require.NoError(t, err)

        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        var name string
        var status string
        err = conn.QueryRow(ctx, `SELECT name, status FROM product WHERE id = $1`, productID).
            Scan(&name, &status)
        require.NoError(t, err)
        require.Equal(t, "Coffee", name)
        require.Equal(t, string(contract.ProductStatusPending), status)
    })

    t.Run("when_create_duplicate_then_already_exists", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Another",
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })

    t.Run("when_get_product_then_parameters_returned", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Coffee",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("when_get_not_existing_product_then_not_found", func(t *testing.T) {
        _, err := service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}
