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

    cleanupProducts(t, ctx, []string{productID})
}

func cleanupProducts(t *testing.T, ctx context.Context, productIDList []string) {
    t.Helper()

    if len(productIDList) == 0 {
        return
    }

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)
    defer func() {
        require.NoError(t, conn.Close(ctx))
    }()

    _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, productIDList)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, productIDList)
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

func TestServiceGetProductTimestamps(t *testing.T) {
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

    t.Run("when_get_product_with_timestamps_then_dates_returned", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{
            ProductID:         productID,
            IncludeTimestamps: true,
        })
        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })
}

func TestServiceUpdateProduct(t *testing.T) {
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

    t.Run("when_update_product_name_then_name_updated", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Tea",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("when_update_product_same_name_then_name_not_changed", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })
        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("when_update_product_with_extended_fields_then_fields_updated", func(t *testing.T) {
        newCategory := "Food"
        newPrice := uint64(2500)

        err := service.UpdateProduct(ctx, contract.UpdateProduct{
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
    })

    t.Run("when_update_missing_product_then_not_found", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "NewName",
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceUpdateApprovedProductReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Old approved",
    })
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    t.Run("when_update_approved_product_name_then_returns_to_pending", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "New approved",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })
}

func TestServiceUpdateRejectedProductReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Old rejected",
    })
    require.NoError(t, err)

    err = service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    t.Run("when_update_rejected_product_name_then_returns_to_pending", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "New rejected",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.RejectionReason)
    })
}

func TestServiceUpdateProductConcurrent(t *testing.T) {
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
                Name:      "Name-" + uuid.NewString(),
            })

            mu.Lock()
            switch {
            case err == nil:
                successCount++
            case assert.ErrorIs(t, err, contract.ErrProductAlreadyChanged):
                conflictCount++
            }
            mu.Unlock()
        }(i)
    }

    wg.Wait()

    assert.GreaterOrEqual(t, successCount, 1)
    assert.GreaterOrEqual(t, conflictCount, 1)
    assert.Equal(t, goroutines, successCount+conflictCount)
}

func TestServiceApproveProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_approve_product_with_moderator_uuid_then_approved", func(t *testing.T) {
        err := service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
    })

    t.Run("when_approve_already_approved_product_then_error_and_history_unchanged", func(t *testing.T) {
        historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)

        historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, historyBefore, historyAfter)
    })

    t.Run("when_approve_own_product_then_error", func(t *testing.T) {
        ownProductID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, ownProductID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: ownProductID,
            UserID:    userID,
            Name:      "OwnApprove",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   ownProductID,
            ModeratorID: userID,
        })
        require.ErrorIs(t, err, contract.ErrSelfModeration)
    })

    t.Run("when_approve_missing_product_then_not_found", func(t *testing.T) {
        err := service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceApproveProductCustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_approve_product_with_custom_reason_then_reason_saved", func(t *testing.T) {
        customReason := "All looks good"

        err := service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
    })
}

func TestServiceRejectProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_reject_product_with_moderator_uuid_then_rejected", func(t *testing.T) {
        err := service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
    })

    t.Run("when_reject_already_rejected_product_then_error_and_history_unchanged", func(t *testing.T) {
        historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)

        historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, historyBefore, historyAfter)
    })

    t.Run("when_reject_missing_product_then_not_found", func(t *testing.T) {
        err := service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_reject_product_with_short_reason_then_error", func(t *testing.T) {
        freshID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, freshID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: freshID, UserID: userID, Name: "FreshReject"})
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   freshID,
            ModeratorID: moderatorID,
            Reason:      "Short",
        })
        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
    })
}

func TestServiceRejectAgainReasonLength(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Run("when_reject_again_with_short_reason_then_error", func(t *testing.T) {
        productID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, productID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShort"})
        require.NoError(t, err)
        err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
        require.NoError(t, err)
        err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShortFixed"})
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Второе отклонение коротко"})
        require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_reject_again_with_long_reason_then_rejected", func(t *testing.T) {
        productID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, productID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainLong"})
        require.NoError(t, err)
        err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
        require.NoError(t, err)
        err = service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainLongFixed"})
        require.NoError(t, err)

        longReason := "Причина отклонения должна содержать не менее пятидесяти символов."
        err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: longReason})
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason(longReason), product.RejectionReason)
    })
}

func TestServiceRejectProductCustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_reject_product_with_custom_reason_then_reason_saved", func(t *testing.T) {
        customReason := "Wrong category"

        err := service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
    })
}

func TestServiceAutoApproveProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    for _, name := range []string{"Кот", "Собака"} {
        t.Run("when_create_"+name+"_then_auto_approved", func(t *testing.T) {
            productID := uuid.NewString()
            t.Cleanup(func() {
                cleanupProduct(t, ctx, productID)
            })

            err := service.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      name,
            })
            require.NoError(t, err)

            product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
            require.NoError(t, err)
            require.Equal(t, contract.Product{
                ID:            productID,
                Name:          name,
                UserID:        userID,
                Status:        contract.ProductStatusApproved,
                ApproveReason: contract.ProductApproveReasonAuto,
            }, product)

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

func TestServiceAutoApprovePriceLimit(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    t.Run("when_create_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, pid)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "Кот",
            Price:     6000,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("when_create_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, pid)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "Кот",
            Price:     5000,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
    })
}

func TestServiceProductHistory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Tea",
    })
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    err = service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    t.Run("when_get_product_history_then_actions_returned", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 4)
        for i := range history {
            require.NotEmpty(t, history[i].ID)
            history[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {Event: contract.EventProductCreated, Name: testProductName},
            {Event: contract.EventProductUpdated, Name: "Tea"},
            {
                Event:         contract.EventProductApproved,
                ModeratorID:   moderatorID,
                Name:          "Tea",
                ApproveReason: contract.ProductApproveReasonModerator,
            },
            {
                Event:           contract.EventProductRejected,
                ModeratorID:     moderatorID,
                Name:            "Tea",
                RejectionReason: contract.ProductRejectionReasonModerator,
            },
        }, history)
    })

    t.Run("when_get_history_with_invalid_uuid_then_error", func(t *testing.T) {
        _, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })
}

func TestServiceProductHistoryEventFilter(t *testing.T) {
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

    err = service.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
        UserID:    userID,
    })
    require.NoError(t, err)

    t.Run("when_get_product_history_filter_by_event_type_then_filtered", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{
            ProductID: productID,
            EventType: contract.EventProductCreated,
        })
        require.NoError(t, err)
        require.Len(t, history, 1)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
    })
}

func TestServiceProductHistoryDateFilter(t *testing.T) {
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
        Name:      "DateRange",
    })
    require.NoError(t, err)

    t.Run("when_get_product_history_with_date_range_then_filtered", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{
            ProductID: productID,
            DateFrom:  "2020-01-01",
            DateTo:    "2020-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, history)
    })
}

func TestServicePendingProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pendingProductID, approvedProductID, rejectedProductID})
    })

    for _, id := range []string{pendingProductID, approvedProductID, rejectedProductID} {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: id,
            UserID:    userID,
            Name:      "Product",
        })
        require.NoError(t, err)
    }

    err := service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)

    t.Run("when_get_pending_products_then_only_pending_returned", func(t *testing.T) {
        products, err := service.PendingProducts(ctx, contract.PendingProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Product", UserID: userID, Status: contract.ProductStatusPending})
        require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Product", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
        require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Product", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    })
}

func TestServicePendingProductsPagination(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pid1, pid2})
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
    require.NoError(t, err)

    t.Run("when_get_pending_products_with_pagination_then_limit_applied", func(t *testing.T) {
        products, err := service.PendingProducts(ctx, contract.PendingProducts{
            Page:  1,
            Limit: 1,
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
    })
}

func TestServiceNameNormalization(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "  Coffee  ",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name)
    })

    t.Run("when_update_product_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "  Green   Tea  ",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name)
    })
}

func TestServiceDeleteProduct(t *testing.T) {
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

    t.Run("when_delete_product_then_product_deleted", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("when_delete_missing_product_then_not_found", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_delete_already_deleted_product_then_error", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })
}

func TestServiceDeleteBlockedProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "DeleteBlocked",
    })
    require.NoError(t, err)

    err = service.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.Error(t, err)
    })
}

func TestServiceDeleteProductWithReason(t *testing.T) {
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
        Name:      "DeleteReason",
    })
    require.NoError(t, err)

    t.Run("when_delete_product_with_reason_then_reason_in_event", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
            Reason:    "No longer needed",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductDeleted, history[1].Event)
        require.Equal(t, "No longer needed", history[1].Reason)
    })
}

func TestServiceRestoreProduct(t *testing.T) {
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

    err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    t.Run("when_restore_deleted_product_then_product_restored", func(t *testing.T) {
        err := service.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("when_restore_missing_product_then_not_found", func(t *testing.T) {
        err := service.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceRejectedProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{rejectedProductID, approvedProductID})
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: rejectedProductID,
        UserID:    userID,
        Name:      "RejectedList",
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedProductID,
        UserID:    userID,
        Name:      "ApprovedList",
    })
    require.NoError(t, err)

    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)

    t.Run("when_get_rejected_products_then_only_rejected_returned", func(t *testing.T) {
        products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: rejectedProductID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
        require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    })
}

func TestServiceListProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pendingProductID, approvedProductID})
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pendingProductID,
        UserID:    userID,
        Name:      "PendingFilter",
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedProductID,
        UserID:    userID,
        Name:      "ApprovedFilter",
    })
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
    require.NoError(t, err)

    t.Run("when_list_products_filter_by_status_then_filtered_returned", func(t *testing.T) {
        pending, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
        require.NoError(t, err)
        require.Contains(t, pending, contract.Product{ID: pendingProductID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
        require.NotContains(t, pending, contract.Product{ID: approvedProductID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

        approved, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
        require.NoError(t, err)
        require.Contains(t, approved, contract.Product{ID: approvedProductID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
        require.NotContains(t, approved, contract.Product{ID: pendingProductID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("when_list_products_without_filters_then_all_returned", func(t *testing.T) {
        products, err := service.ListProducts(ctx, contract.ListProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("when_list_products_filter_by_category_then_filtered_returned", func(t *testing.T) {
        catProductID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, catProductID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: catProductID,
            UserID:    userID,
            Name:      "CategoryFilter",
            Category:  "Drinks",
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: catProductID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
    })

    t.Run("when_list_products_filter_by_price_range_then_filtered_returned", func(t *testing.T) {
        cheapID := uuid.NewString()
        expensiveID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProducts(t, ctx, []string{cheapID, expensiveID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: cheapID,
            UserID:    userID,
            Name:      "Cheap",
            Price:     500,
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: expensiveID,
            UserID:    userID,
            Name:      "Expensive",
            Price:     5000,
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
        require.NoError(t, err)
        require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
        require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
    })

    t.Run("when_list_products_sort_by_price_then_sorted_returned", func(t *testing.T) {
        lowPriceID := uuid.NewString()
        highPriceID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProducts(t, ctx, []string{lowPriceID, highPriceID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: lowPriceID,
            UserID:    userID,
            Name:      "LowPrice",
            Price:     100,
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: highPriceID,
            UserID:    userID,
            Name:      "HighPrice",
            Price:     9999,
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
        require.Contains(t, products, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
    })

    t.Run("when_list_products_sort_by_created_at_then_sorted_returned", func(t *testing.T) {
        products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("when_list_products_filter_by_created_date_then_filtered", func(t *testing.T) {
        products, err := service.ListProducts(ctx, contract.ListProducts{
            CreatedFrom: "2099-01-01",
            CreatedTo:   "2099-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, products)
    })
}

func TestServiceCreateProductCategory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_category_then_category_saved", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Categorized",
            Category:  "Drinks",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Drinks", product.Category)
    })
}

func TestServiceCreateProductPrice(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_price_then_price_saved", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Priced",
            Price:     1500,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, uint64(1500), product.Price)
    })
}

func TestServiceCreateProductQuantity(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_quantity_then_quantity_saved", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Stocked",
            Quantity:  100,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, uint64(100), product.Quantity)
    })
}

func TestServiceUpdateProductPrice(t *testing.T) {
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

    t.Run("when_update_product_price_then_price_updated", func(t *testing.T) {
        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2500,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, uint64(2500), product.Price)
    })

    t.Run("when_update_price_of_missing_product_then_not_found", func(t *testing.T) {
        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Price:     2500,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_product_price_exceeds_max_then_error", func(t *testing.T) {
        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     10_000_001,
        })
        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })
}

func TestServiceUpdateApprovedProductPriceChange(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    createAndApprove := func(t *testing.T, name string) (string, func()) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, pid)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: name, Price: 1000})
        require.NoError(t, err)
        err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
        require.NoError(t, err)

        return pid, func() {}
    }

    t.Run("when_update_approved_product_price_increase_over_30_percent_then_returns_to_moderation", func(t *testing.T) {
        pid, _ := createAndApprove(t, "PriceJumpUp")

        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: pid, UserID: userID, Price: 1310})
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("when_update_approved_product_price_exactly_30_percent_then_stays_approved", func(t *testing.T) {
        pid, _ := createAndApprove(t, "PriceBoundary")

        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: pid, UserID: userID, Price: 1300})
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
    })
}

func TestServiceUpdateProductQuantity(t *testing.T) {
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

    t.Run("when_update_product_quantity_then_quantity_updated", func(t *testing.T) {
        err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  50,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, uint64(50), product.Quantity)
    })

    t.Run("when_update_quantity_of_missing_product_then_not_found", func(t *testing.T) {
        err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Quantity:  50,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceLowStockEvent(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:         productID,
        UserID:            userID,
        Name:              "LowStock",
        Quantity:          100,
        LowStockThreshold: 10,
    })
    require.NoError(t, err)

    t.Run("when_quantity_below_threshold_then_quantity_changed_event_recorded", func(t *testing.T) {
        err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  5,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 5,
        })
    })
}

func TestServicePriceChangeHistory(t *testing.T) {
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
        Name:      "PriceHistory",
    })
    require.NoError(t, err)

    t.Run("when_get_price_change_history_then_events_returned", func(t *testing.T) {
        err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2000,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event: contract.EventProductPriceChanged,
            Price: 2000,
        })
    })
}

func TestServiceQuantityChangeHistory(t *testing.T) {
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
        Name:      "QuantityHistory",
    })
    require.NoError(t, err)

    t.Run("when_get_quantity_change_history_then_events_returned", func(t *testing.T) {
        err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  75,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 75,
        })
    })
}

func TestServiceFullProductHistory(t *testing.T) {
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
        Name:      "FullHistory",
    })
    require.NoError(t, err)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "FullHistoryUpdated",
    })
    require.NoError(t, err)

    t.Run("when_get_full_product_history_then_all_actions_returned", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.GreaterOrEqual(t, len(history), 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, contract.EventProductUpdated, history[1].Event)
    })
}

func TestServiceBlockProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    t.Run("when_block_product_then_product_blocked", func(t *testing.T) {
        err := service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("when_block_missing_product_then_not_found", func(t *testing.T) {
        err := service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_block_already_deleted_product_then_error", func(t *testing.T) {
        deletedID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, deletedID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: deletedID, UserID: userID, Name: "BlockDeleted"})
        require.NoError(t, err)
        err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: deletedID, UserID: userID})
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   deletedID,
            ModeratorID: moderatorID,
        })
        require.Error(t, err)
    })
}

func TestServiceBlockProductWithReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "BlockWithReason",
    })
    require.NoError(t, err)

    t.Run("when_block_product_with_reason_then_reason_saved", func(t *testing.T) {
        err := service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      "Violates policy",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductBlocked, history[1].Event)
        require.Equal(t, "Violates policy", history[1].Reason)
    })
}

func TestServiceUnblockProduct(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    err = service.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    t.Run("when_unblock_blocked_product_then_product_unblocked", func(t *testing.T) {
        err := service.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("when_unblock_missing_product_then_not_found", func(t *testing.T) {
        err := service.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestServiceModerationStatistics(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{approvedID, rejectedID})
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
    require.NoError(t, err)
    err = service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
    require.NoError(t, err)
    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
    require.NoError(t, err)
    err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
    require.NoError(t, err)

    t.Run("when_get_moderation_statistics_then_stats_returned", func(t *testing.T) {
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
    })
}

func TestServiceModerationStatisticsByModerator(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"})
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    t.Run("when_get_moderation_statistics_with_moderator_breakdown_then_by_moderator_populated", func(t *testing.T) {
        stats, err := service.ModerationStatistics(ctx, contract.ModerationStatistics{
            DateFrom: "2024-01-01",
            DateTo:   "2030-12-31",
        })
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
    })
}

func TestServiceRequirePriceQuantity(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    t.Run("when_create_product_with_require_price_and_zero_price_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               userID,
            Name:                 "NoPrice",
            RequirePriceQuantity: true,
            Price:                0,
            Quantity:             100,
        })
        require.ErrorIs(t, err, contract.ErrProductPriceRequired)
    })

    t.Run("when_create_product_with_require_quantity_and_zero_quantity_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               userID,
            Name:                 "NoQuantity",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             0,
        })
        require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
    })
}

func TestServiceCreateProductIdempotency(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_idempotency_key_then_no_duplicate", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      productID,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      productID,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Idempotent", product.Name)
    })
}

func TestServiceCreateProductTooLongName(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    t.Run("when_create_product_with_too_long_name_then_error", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "A" + string(make([]byte, 200)),
        })
        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })
}

func TestServiceCreateProductDescription(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("when_create_product_with_description_then_description_saved", func(t *testing.T) {
        desc := "Freshly brewed coffee beans"

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   productID,
            UserID:      userID,
            Name:        "Described",
            Description: desc,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, desc, product.Description)
    })
}

func TestServiceFraudulentDescription(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Run("when_create_product_with_free_keyword_in_description_then_auto_rejected", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, pid)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   pid,
            UserID:      userID,
            Name:        "FreeKeyword",
            Description: "Получите подарок бесплатно при покупке",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
    })

    t.Run("when_approve_auto_rejected_product_then_error", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, pid)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   pid,
            UserID:      userID,
            Name:        "NoManualApprove",
            Description: "Товар бесплатно",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
    })
}

func TestServiceSearchProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "UniqueSearchName",
    })
    require.NoError(t, err)

    t.Run("when_search_products_by_name_then_matching_products_returned", func(t *testing.T) {
        products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("when_search_products_in_description_then_matching_returned", func(t *testing.T) {
        descProductID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, descProductID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   descProductID,
            UserID:      userID,
            Name:        "SearchDesc",
            Description: "This is a unique description",
        })
        require.NoError(t, err)

        products, err := service.SearchProducts(ctx, contract.SearchProducts{
            Query:    "unique",
            SearchIn: "description",
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
        require.Equal(t, descProductID, products[0].ID)
    })

    t.Run("when_search_products_case_insensitive_then_matching_returned", func(t *testing.T) {
        caseProductID := uuid.NewString()
        t.Cleanup(func() {
            cleanupProduct(t, ctx, caseProductID)
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: caseProductID,
            UserID:    userID,
            Name:      "CaseSensitive",
        })
        require.NoError(t, err)

        products, err := service.SearchProducts(ctx, contract.SearchProducts{
            Query: "casesensitive",
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
        require.Contains(t, products[0].ID, caseProductID)
    })
}
