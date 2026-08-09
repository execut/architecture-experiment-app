package products

import (
    "context"
    "errors"
    "fmt"
    "sync"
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

    t.Run("when_update_product_name_then_name_updated", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name)
    })

    t.Run("when_update_product_same_name_then_not_changed", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })
        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("when_update_not_existing_product_then_not_found", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "NewName",
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_concurrent_update_then_one_success_and_conflicts", func(t *testing.T) {
        const goroutines = 10
        var wg sync.WaitGroup
        var mu sync.Mutex
        successCount := 0
        conflictCount := 0

        for i := range goroutines {
            wg.Add(1)
            go func(idx int) {
                defer wg.Done()

                err := service.UpdateProduct(ctx, contract.UpdateProduct{
                    ProductID: productID,
                    UserID:    userID,
                    Name:      "Name-" + fmt.Sprintf("%d", idx),
                })

                mu.Lock()
                switch {
                case err == nil:
                    successCount++
                case errors.Is(err, contract.ErrProductAlreadyChanged):
                    conflictCount++
                default:
                    t.Error(err)
                }
                mu.Unlock()
            }(i)
        }

        wg.Wait()

        require.GreaterOrEqual(t, successCount, 1)
        require.GreaterOrEqual(t, conflictCount, 1)
        require.Equal(t, goroutines, successCount+conflictCount)
    })

    t.Run("when_approve_product_then_approved", func(t *testing.T) {
        err := service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
    })

    t.Run("when_approve_already_approved_then_error", func(t *testing.T) {
        err := service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
    })

    t.Run("when_reject_product_then_rejected", func(t *testing.T) {
        err := service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
    })

    t.Run("when_reject_already_rejected_then_error", func(t *testing.T) {
        err := service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
    })
}

func TestService_CreateProduct_AutoApproveIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    names := []string{"Кот", "Собака"}

    for _, name := range names {
        name := name
        t.Run("when_create_"+name+"_then_auto_approved", func(t *testing.T) {
            t.Parallel()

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

            err := service.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      name,
            })
            require.NoError(t, err)

            product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
            require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

            history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
            require.NoError(t, err)
            require.Len(t, history, 2)
            require.Equal(t, contract.EventProductCreated, history[0].Event)
            require.Equal(t, name, history[0].Name)
            require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
            require.Equal(t, name, history[1].Name)
            require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
        })
    }
}

func TestService_ProductHistory_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Coffee"})
    require.NoError(t, err)
    err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "Tea"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 4)
    for i := range history {
        require.NotEmpty(t, history[i].ID)
        history[i].ID = ""
    }
    require.Equal(t, []contract.ProductHistoryRow{
        {Event: contract.EventProductCreated, Name: "Coffee"},
        {Event: contract.EventProductUpdated, Name: "Tea"},
        {Event: contract.EventProductApproved, ModeratorID: moderatorID, Name: "Tea", ApproveReason: contract.ProductApproveReasonModerator},
        {Event: contract.EventProductRejected, ModeratorID: moderatorID, Name: "Tea", RejectionReason: contract.ProductRejectionReasonModerator},
    }, history)
}

func TestService_Reapprove_HistoryUnchanged(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Approved"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})

    require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
    historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, historyBefore, historyAfter)
}

func TestService_Rereject_HistoryUnchanged(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Rejected"})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)

    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})

    require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
    historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, historyBefore, historyAfter)
}

func TestService_UpdateApprovedProduct_ReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Old approved"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "New approved"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
}

func TestService_UpdateRejectedProduct_ReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Old rejected"})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "New rejected"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.RejectionReason)
}

func TestService_PendingProducts_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{pendingProductID, approvedProductID, rejectedProductID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingProductID, UserID: userID, Name: "Pending"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedProductID, UserID: userID, Name: "Approved list"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedProductID, UserID: userID, Name: "Rejected list"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)

    products, err := service.PendingProducts(ctx, contract.PendingProducts{})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestService_DeleteProduct_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToDelete"})
    require.NoError(t, err)

    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusDeleted, product.Status)
}

func TestService_DeleteAlreadyDeletedProduct_Error(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DoubleDelete"})
    require.NoError(t, err)
    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})

    require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
}

func TestService_RestoreProduct_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToRestore"})
    require.NoError(t, err)
    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    err = service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.NotEqual(t, contract.ProductStatusDeleted, product.Status)
}

func TestService_RestoreProduct_ReturnsPending(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RestorePending"})
    require.NoError(t, err)
    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    err = service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestService_RejectedProducts_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    rejectedListID := uuid.NewString()
    approvedListID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{rejectedListID, approvedListID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedListID, UserID: userID, Name: "RejectedList"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedListID, UserID: userID, Name: "ApprovedList"})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedListID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedListID, ModeratorID: moderatorID})
    require.NoError(t, err)

    products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: rejectedListID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    require.NotContains(t, products, contract.Product{ID: approvedListID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestService_ListProducts_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pendingFilterID := uuid.NewString()
    approvedFilterID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{pendingFilterID, approvedFilterID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingFilterID, UserID: userID, Name: "PendingFilter"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedFilterID, UserID: userID, Name: "ApprovedFilter"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedFilterID, ModeratorID: moderatorID})
    require.NoError(t, err)

    pendingProducts, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
    require.NoError(t, err)
    require.Contains(t, pendingProducts, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, pendingProducts, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

    approvedProducts, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
    require.NoError(t, err)
    require.Contains(t, approvedProducts, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, approvedProducts, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestService_ApproveProduct_CustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomApprove"})
    require.NoError(t, err)

    customReason := "All looks good"
    err = service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      customReason,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusApproved, product.Status)
    require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
}

func TestService_RejectProduct_CustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomReject"})
    require.NoError(t, err)

    customReason := "Wrong category"
    err = service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      customReason,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
}

func TestService_CreateProduct_Category_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Categorized",
        Category:  "Drinks",
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Drinks", product.Category)
}

func TestService_CreateProduct_Price_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Priced",
        Price:     1500,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(1500), product.Price)
}

func TestService_CreateProduct_Quantity_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Stocked",
        Quantity:  100,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(100), product.Quantity)
}

func TestService_UpdateProductPrice_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceUpdate"})
    require.NoError(t, err)

    newPrice := uint64(2500)
    err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: newPrice})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, newPrice, product.Price)
}

func TestService_UpdateProductQuantity_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityUpdate"})
    require.NoError(t, err)

    newQuantity := uint64(50)
    err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: newQuantity})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, newQuantity, product.Quantity)
}

func TestService_LowStock_EventRecorded(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:         productID,
        UserID:            userID,
        Name:              "LowStock",
        Quantity:          100,
        LowStockThreshold: 10,
    })
    require.NoError(t, err)

    err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 5})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event:    contract.EventProductQuantityChanged,
        Quantity: 5,
    })
}

func TestService_PriceChange_EventRecorded(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceHistory"})
    require.NoError(t, err)

    err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2000})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event: contract.EventProductPriceChanged,
        Price: 2000,
    })
}

func TestService_QuantityChange_EventRecorded(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityHistory"})
    require.NoError(t, err)

    err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 75})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event:    contract.EventProductQuantityChanged,
        Quantity: 75,
    })
}

func TestService_FullHistory_EventOrder(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "FullHistory"})
    require.NoError(t, err)
    err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "FullHistoryUpdated"})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.GreaterOrEqual(t, len(history), 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, contract.EventProductUpdated, history[1].Event)
}

func TestService_BlockProduct_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToBlock"})
    require.NoError(t, err)

    err = service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)
}

func TestService_UnblockProduct_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToUnblock"})
    require.NoError(t, err)
    err = service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    err = service.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
}

func TestService_SearchProducts_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"})
    require.NoError(t, err)

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestService_ListProducts_FilterByCategory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    catFilterID := uuid.NewString()
    otherCatID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{catFilterID, otherCatID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: catFilterID, UserID: userID, Name: "CategoryFilter", Category: "Drinks"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "OtherCategory", Category: "Food"})
    require.NoError(t, err)

    products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
    require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
}

func TestService_ListProducts_FilterByPriceRange(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{cheapID, expensiveID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
    require.NoError(t, err)

    products, err := service.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
    require.NoError(t, err)
    require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
    require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestService_ListProducts_SortByPrice(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{lowPriceID, highPriceID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: lowPriceID, UserID: userID, Name: "LowPrice", Price: 100})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: highPriceID, UserID: userID, Name: "HighPrice", Price: 9999})
    require.NoError(t, err)

    productsAsc, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
    require.NoError(t, err)
    require.Contains(t, productsAsc, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
    require.Contains(t, productsAsc, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestService_ListProducts_SortByCreatedAt(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    oldProductID := uuid.NewString()
    newProductID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{oldProductID, newProductID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: oldProductID, UserID: userID, Name: "OldProduct"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: newProductID, UserID: userID, Name: "NewProduct"})
    require.NoError(t, err)

    products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: oldProductID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
    require.Contains(t, products, contract.Product{ID: newProductID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
}

func TestService_ModerationStatistics_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    statsApprovedID := uuid.NewString()
    statsRejectedID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{statsApprovedID, statsRejectedID}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: statsApprovedID, UserID: userID, Name: "StatsApproved"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: statsRejectedID, UserID: userID, Name: "StatsRejected"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: statsApprovedID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: statsRejectedID, ModeratorID: moderatorID})
    require.NoError(t, err)

    stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{
        DateFrom: "2024-01-01",
        DateTo:   "2030-12-31",
    })
    require.NoError(t, err)
    require.NotEmpty(t, stats.PeriodStart)
    require.NotEmpty(t, stats.PeriodEnd)
    require.GreaterOrEqual(t, stats.TotalCreated, uint64(2))
    require.GreaterOrEqual(t, stats.TotalApproved, uint64(1))
    require.GreaterOrEqual(t, stats.TotalRejected, uint64(1))
}

func TestService_UpdateProduct_ExtendedFields_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ExtendedUpdate"})
    require.NoError(t, err)

    newCategory := "Food"
    newPrice := uint64(2500)
    err = service.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "Updated",
        NewCategory: &newCategory,
        NewPrice:    &newPrice,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Updated", product.Name)
    require.Equal(t, "Food", product.Category)
    require.Equal(t, uint64(2500), product.Price)
}

func TestService_GetProduct_Timestamps_Integration(t *testing.T) {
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

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Timestamps"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID, IncludeTimestamps: true})
    require.NoError(t, err)
    require.NotEmpty(t, product.CreatedAt)
    require.NotEmpty(t, product.UpdatedAt)
}

func TestService_PendingProducts_Pagination(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{pid1, pid2}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
    require.NoError(t, err)

    products, err := service.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
    require.NoError(t, err)
    require.Len(t, products, 1)
}

func TestService_ListProducts_FilterByCreatedDate(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateFilter"})
    require.NoError(t, err)

    products, err := service.ListProducts(ctx, contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })
    require.NoError(t, err)
    require.Empty(t, products)
}

func TestService_SearchProducts_ByDescription(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{pid, otherPid}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
    require.NoError(t, err)

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})
    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestService_SearchProducts_All(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "MatchName", Description: "unrelated"})
    require.NoError(t, err)

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "MatchName", SearchIn: "all"})
    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestService_SearchProducts_CaseInsensitive(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        ids := []string{pid1, pid2}
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, ids)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, ids)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "CaseSensitive"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "OtherProduct"})
    require.NoError(t, err)

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "casesensitive"})
    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Contains(t, products[0].ID, pid1)
}

func TestService_ProductHistory_FilterByEventType(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "EventFilter"})
    require.NoError(t, err)
    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid, EventType: contract.EventProductCreated})
    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestService_BlockProduct_WithReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "BlockWithReason"})
    require.NoError(t, err)

    err = service.BlockProduct(ctx, contract.BlockProduct{ProductID: pid, ModeratorID: moderatorID, Reason: "Violates policy"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductBlocked, history[1].Event)
    require.Equal(t, "Violates policy", history[1].Reason)
}

func TestService_DeleteProduct_WithReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DeleteReason"})
    require.NoError(t, err)

    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID, Reason: "No longer needed"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusDeleted, product.Status)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductDeleted, history[1].Event)
    require.Equal(t, "No longer needed", history[1].Reason)
}

func TestService_ModerationStatistics_ByModerator(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "StatsByMod"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
    require.NoError(t, err)

    stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{DateFrom: "2024-01-01", DateTo: "2030-12-31"})
    require.NoError(t, err)
    require.NotEmpty(t, stats.ByModerator)
    found := false
    for _, m := range stats.ByModerator {
        if m.ModeratorID == moderatorID {
            require.GreaterOrEqual(t, m.TotalApproved, uint64(1))
            found = true
        }
    }
    require.True(t, found)
}

func TestService_ProductHistory_DateRange(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateRange"})
    require.NoError(t, err)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid, DateFrom: "2020-01-01", DateTo: "2020-12-31"})
    require.NoError(t, err)
    require.Empty(t, history)
}

func TestService_CreateProduct_Idempotency_Integration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()

    service, err := NewService(ctx, testDatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, testDatabaseURL)
        require.NoError(t, err)
        defer conn.Close(ctx)

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
        require.NoError(t, err)
        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
        require.NoError(t, err)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}
