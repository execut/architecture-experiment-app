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

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    svc, err := app.NewApplication(ctx)
    require.NoError(t, err)

    verifyPool, err := pgxpool.New(ctx, app.DatabaseURL)
    require.NoError(t, err)
    t.Cleanup(func() {
        verifyPool.Close()
    })

    productID := uuid.NewString()
    userID := uuid.NewString()
    productName := "Coffee"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      productName,
        })
        require.NoError(t, err)

        var name string
        var status string
        err = verifyPool.QueryRow(ctx, `
            SELECT name, status
            FROM product
            WHERE id = $1
        `, productID).Scan(&name, &status)
        require.NoError(t, err)
        require.Equal(t, productName, name)
        require.Equal(t, string(contract.ProductStatusPending), status)
    })

    t.Run("create_duplicate", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      productName,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })

    t.Run("get", func(t *testing.T) {
        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   productName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("get_not_found", func(t *testing.T) {
        _, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}
