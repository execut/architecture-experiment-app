package products_test

import (
    "context"
    "errors"
    "fmt"
    "sync"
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
    moderatorID := uuid.NewString()
    productName := "Coffee"
    updatedName := "Tea"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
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

    t.Run("update", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      updatedName,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, updatedName, product.Name)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("update_not_found", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "NewName",
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("approve", func(t *testing.T) {
        err := svc.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
    })

    t.Run("approve_not_found", func(t *testing.T) {
        err := svc.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: uuid.NewString(),
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("reject", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
    })

    t.Run("reject_not_found", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: uuid.NewString(),
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("history", func(t *testing.T) {
        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 4)
        for i := range history {
            require.NotEmpty(t, history[i].ID)
            history[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {
                Event: contract.EventProductCreated,
                Name:  productName,
            },
            {
                Event: contract.EventProductUpdated,
                Name:  updatedName,
            },
            {
                Event:         contract.EventProductApproved,
                ModeratorID:   moderatorID,
                Name:          updatedName,
                ApproveReason: contract.ProductApproveReasonModerator,
            },
            {
                Event:           contract.EventProductRejected,
                ModeratorID:     moderatorID,
                Name:            updatedName,
                RejectionReason: contract.ProductRejectionReasonModerator,
            },
        }, history)
    })
}

func TestProductAutoApproveLifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    svc, err := app.NewApplication(ctx)
    require.NoError(t, err)

    verifyPool, err := pgxpool.New(ctx, app.DatabaseURL)
    require.NoError(t, err)
    t.Cleanup(func() {
        verifyPool.Close()
    })

    userID := uuid.NewString()

    autoApprovable := []string{"Кот", "Собака"}
    for _, productName := range autoApprovable {
        productName := productName
        productID := uuid.NewString()

        t.Cleanup(func() {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        })

        t.Run("create_and_autoapprove_"+productName, func(t *testing.T) {
            err := svc.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      productName,
            })
            require.NoError(t, err)

            product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
            require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

            history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
            require.NoError(t, err)
            require.Len(t, history, 2)
            require.Equal(t, contract.EventProductCreated, history[0].Event)
            require.Equal(t, productName, history[0].Name)
            require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
            require.Equal(t, productName, history[1].Name)
            require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
        })
    }
}

func TestProductReModerationLifecycle(t *testing.T) {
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
    moderatorID := uuid.NewString()
    productName := "Old approved"
    updatedName := "New approved"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      productName,
        })
        require.NoError(t, err)
    })

    t.Run("approve", func(t *testing.T) {
        err := svc.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
    })

    t.Run("update_returns_to_pending", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      updatedName,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })
}

func TestProductRejectedToPendingLifecycle(t *testing.T) {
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
    moderatorID := uuid.NewString()
    productName := "Old rejected"
    updatedName := "New rejected"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      productName,
        })
        require.NoError(t, err)
    })

    t.Run("reject", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
    })

    t.Run("update_returns_to_pending", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      updatedName,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.RejectionReason)
    })
}

func TestProductConcurrentUpdate(t *testing.T) {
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

    err = svc.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      productName,
    })
    require.NoError(t, err)

    const goroutines = 10
    var wg sync.WaitGroup
    var mu sync.Mutex
    successCount := 0
    conflictCount := 0
    failed := false

    for i := range goroutines {
        wg.Add(1)
        go func(idx int) {
            defer wg.Done()

            err := svc.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      fmt.Sprintf("Name-%d", idx),
            })

            mu.Lock()
            switch {
            case err == nil:
                successCount++
            case errors.Is(err, contract.ErrProductAlreadyChanged):
                conflictCount++
            default:
                failed = true
                t.Error(err)
            }
            mu.Unlock()
        }(i)
    }

    wg.Wait()

    if failed {
        t.FailNow()
    }
    require.GreaterOrEqual(t, successCount, 1)
    require.GreaterOrEqual(t, conflictCount, 1)
    require.Equal(t, goroutines, successCount+conflictCount)
}
