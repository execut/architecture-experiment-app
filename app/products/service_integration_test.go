package products_test

import (
    "context"
    "errors"
    "fmt"
    "sync"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    testhelper "architecture-bricks/app/products/tests_common"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func cleanupProduct(t *testing.T, ctx context.Context, databaseURL, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, databaseURL)
    require.NoError(t, err)
    defer conn.Close(ctx)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func TestServiceCreateProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testhelper.TestProductName,
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   testhelper.TestProductName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("update_name", func(t *testing.T) {
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name)
    })

    t.Run("approve", func(t *testing.T) {
        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
    })

    t.Run("reject", func(t *testing.T) {
        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
    })

    t.Run("delete", func(t *testing.T) {
        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("restore", func(t *testing.T) {
        err = service.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: productID,
            UserID:    userID,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, history, 5)
        for i := range history {
            require.NotEmpty(t, history[i].ID)
            history[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {Event: contract.EventProductCreated, Name: testhelper.TestProductName},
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
            {Event: contract.EventProductDeleted},
        }, history)
    })
}

func TestServiceCreateProductAutoApprove_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_cat_auto_approved", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Кот",
        })

        require.NoError(t, err)
    })

    t.Run("get_auto_approved", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:            productID,
            Name:          "Кот",
            UserID:        userID,
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonAuto,
        }, product)
    })

    t.Run("history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, "Кот", history[0].Name)
        require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
        require.Equal(t, "Кот", history[1].Name)
        require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
    })
}

func TestServiceUpdateApprovedProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Old approved",
        })

        require.NoError(t, err)
    })

    t.Run("approve", func(t *testing.T) {
        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)
    })

    t.Run("edit_approved_resets_to_pending", func(t *testing.T) {
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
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

func TestServiceUpdateRejectedProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Old rejected",
        })

        require.NoError(t, err)
    })

    t.Run("reject", func(t *testing.T) {
        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)
    })

    t.Run("edit_rejected_resets_to_pending", func(t *testing.T) {
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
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

func TestServicePendingProducts_WhenMixedStatuses_ThenOnlyPendingReturned(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{pendingProductID, approvedProductID, rejectedProductID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    for _, id := range []string{pendingProductID, approvedProductID, rejectedProductID} {
        require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: id,
            UserID:    userID,
            Name:      "Pending list",
        }))
    }

    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedProductID,
        ModeratorID: moderatorID,
    }))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   rejectedProductID,
        ModeratorID: moderatorID,
    }))

    products, err := service.PendingProducts(ctx, contract.PendingProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Pending list", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Pending list", UserID: userID, Status: contract.ProductStatusApproved})
    require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Pending list", UserID: userID, Status: contract.ProductStatusRejected})
}

func TestServiceNormalizeName_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_spaces", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "  Coffee  ",
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name)
    })

    t.Run("update_with_spaces", func(t *testing.T) {
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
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

func TestServiceRejectedProducts_WhenMixedStatuses_ThenOnlyRejectedReturned(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    rejectedProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{rejectedProductID, approvedProductID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    for _, id := range []string{rejectedProductID, approvedProductID} {
        require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: id,
            UserID:    userID,
            Name:      "List",
        }))
    }

    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   rejectedProductID,
        ModeratorID: moderatorID,
    }))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedProductID,
        ModeratorID: moderatorID,
    }))

    products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: rejectedProductID, Name: "List", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "List", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestServiceListProducts_WhenStatusFilter_ThenFilteredProductsReturned(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{pendingID, approvedID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pendingID, UserID: userID, Name: "PendingFilter",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedID, UserID: userID, Name: "ApprovedFilter",
    }))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID: approvedID, ModeratorID: moderatorID,
    }))

    pending, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
    require.NoError(t, err)
    require.Contains(t, pending, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, pending, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved})

    approved, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
    require.NoError(t, err)
    require.Contains(t, approved, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, approved, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestServiceApproveProductCustomReason_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "CustomApprove",
        })

        require.NoError(t, err)
    })

    t.Run("approve_custom_reason", func(t *testing.T) {
        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "All looks good",
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReason("All looks good"), product.ApproveReason)
    })
}

func TestServiceRejectProductCustomReason_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "CustomReject",
        })

        require.NoError(t, err)
    })

    t.Run("reject_custom_reason", func(t *testing.T) {
        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Wrong category",
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
    })
}

func TestServiceCreateProductCategory_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_category", func(t *testing.T) {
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
    })
}

func TestServiceCreateProductPrice_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_price", func(t *testing.T) {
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
    })
}

func TestServiceCreateProductQuantity_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_quantity", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Stocked",
            Quantity:  10,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, uint64(10), product.Quantity)
    })
}

func TestServiceUpdateProductPrice_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "PriceUpdate",
        })

        require.NoError(t, err)
    })

    t.Run("update_price", func(t *testing.T) {
        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2500,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, uint64(2500), product.Price)
    })
}

func TestServiceUpdateProductQuantity_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "QuantityUpdate",
        })

        require.NoError(t, err)
    })

    t.Run("update_quantity", func(t *testing.T) {
        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  50,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, uint64(50), product.Quantity)
    })
}

func TestServiceLowStockNotification_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_low_stock_threshold", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:         productID,
            UserID:            userID,
            Name:              "LowStock",
            Quantity:          10,
            LowStockThreshold: 5,
        })

        require.NoError(t, err)
    })

    t.Run("update_quantity_below_threshold", func(t *testing.T) {
        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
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

func TestServicePriceChangeHistory_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "PriceHistory",
        })

        require.NoError(t, err)
    })

    t.Run("update_price", func(t *testing.T) {
        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2000,
        })

        require.NoError(t, err)
    })

    t.Run("price_history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event: contract.EventProductPriceChanged,
            Price: 2000,
        })
    })
}

func TestServiceQuantityChangeHistory_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "QuantityHistory",
        })

        require.NoError(t, err)
    })

    t.Run("update_quantity", func(t *testing.T) {
        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  75,
        })

        require.NoError(t, err)
    })

    t.Run("quantity_history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 75,
        })
    })
}

func TestServiceFullHistory_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "FullHistory",
        })

        require.NoError(t, err)
    })

    t.Run("update_name", func(t *testing.T) {
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "FullHistoryUpdated",
        })

        require.NoError(t, err)
    })

    t.Run("full_history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.GreaterOrEqual(t, len(history), 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, contract.EventProductUpdated, history[1].Event)
    })
}

func TestServiceBlockProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ToBlock",
        })

        require.NoError(t, err)
    })

    t.Run("block", func(t *testing.T) {
        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })
}

func TestServiceUnblockProduct_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ToUnblock",
        })

        require.NoError(t, err)
    })

    t.Run("block", func(t *testing.T) {
        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)
    })

    t.Run("unblock", func(t *testing.T) {
        err = service.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
    })
}

func TestServiceSearchProductsByName_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "UniqueSearchName",
        })

        require.NoError(t, err)
    })

    t.Run("search_by_name", func(t *testing.T) {
        products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
    })
}

func TestServiceListProductsByCategory_WhenMixedCategories_ThenOnlyCategoryReturned(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    catID := uuid.NewString()
    otherID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{catID, otherID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: catID, UserID: userID, Name: "CategoryFilter", Category: "Drinks",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: otherID, UserID: userID, Name: "OtherCategory", Category: "Food",
    }))

    products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: catID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
    require.NotContains(t, products, contract.Product{ID: otherID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
}

func TestServiceListProductsByPriceRange_WhenPricesOutsideRange_ThenExcluded(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{cheapID, expensiveID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500,
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000,
    }))

    products, err := service.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

    require.NoError(t, err)
    require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
    require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestServiceListProductsSortByPrice_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    lowID := uuid.NewString()
    highID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{lowID, highID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100,
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999,
    }))

    products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
    require.Contains(t, products, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestServiceListProductsSortByCreatedAt_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    oldID := uuid.NewString()
    newID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{oldID, newID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: oldID, UserID: userID, Name: "OldProduct",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: newID, UserID: userID, Name: "NewProduct",
    }))

    products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: oldID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
    require.Contains(t, products, contract.Product{ID: newID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
}

func TestServiceModerationStatistics_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{approvedID, rejectedID} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedID, UserID: userID, Name: "StatsApproved",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: rejectedID, UserID: userID, Name: "StatsRejected",
    }))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID: approvedID, ModeratorID: moderatorID,
    }))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{
        ProductID: rejectedID, ModeratorID: moderatorID,
    }))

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

func TestServiceCreateProductDescription_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_description", func(t *testing.T) {
        desc := "Freshly brewed coffee beans"

        err = service.CreateProduct(ctx, contract.CreateProduct{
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

func TestServiceExtendedUpdate_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ExtendedUpdate",
        })

        require.NoError(t, err)
    })

    t.Run("extended_update", func(t *testing.T) {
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
    })
}

func TestServiceGetProductTimestamps_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Timestamps",
        })

        require.NoError(t, err)
    })

    t.Run("get_with_timestamps", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{
            ProductID:         productID,
            IncludeTimestamps: true,
        })

        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })
}

func TestServicePendingProductsPagination_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{pid1, pid2} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid1, UserID: userID, Name: "Pagination1",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid2, UserID: userID, Name: "Pagination2",
    }))

    products, err := service.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})

    require.NoError(t, err)
    require.Len(t, products, 1)
}

func TestServiceListProductsByCreatedRange_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID, UserID: userID, Name: "DateFilter",
    }))

    products, err := service.ListProducts(ctx, contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, products)
}

func TestServiceSearchProductsInDescription_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{pid, otherPid} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid, UserID: userID, Name: "SearchDesc1", Description: "UniqSearchXYZabc",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: otherPid, UserID: userID, Name: "OtherProduct1", Description: "Some other description",
    }))

    products, err := service.SearchProducts(ctx, contract.SearchProducts{
        Query:    "uniqsearchxyzabc",
        SearchIn: "description",
    })

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestServiceSearchCaseInsensitive_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{pid, otherPid} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid, UserID: userID, Name: "ZxqCaseInsensitive",
    }))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: otherPid, UserID: userID, Name: "OtherProduct",
    }))

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "zxqcaseinsensitive"})

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestServiceProductHistoryEventFilter_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID, UserID: userID, Name: "EventFilter",
    }))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID, UserID: userID,
    }))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        EventType: contract.EventProductCreated,
    })

    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestServiceBlockProductWithReason_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "BlockWithReason",
        })

        require.NoError(t, err)
    })

    t.Run("block_with_reason", func(t *testing.T) {
        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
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

func TestServiceDeleteProductWithReason_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "DeleteReason",
        })

        require.NoError(t, err)
    })

    t.Run("delete_with_reason", func(t *testing.T) {
        err = service.DeleteProduct(ctx, contract.DeleteProduct{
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

func TestServiceModerationStatisticsByModerator_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID, UserID: userID, Name: "StatsByMod",
    }))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID: productID, ModeratorID: moderatorID,
    }))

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
}

func TestServiceProductHistoryDateRange_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID, UserID: userID, Name: "DateRange",
    }))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        DateFrom:  "2020-01-01",
        DateTo:    "2020-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, history)
}

func TestServiceCreateProductIdempotency_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    t.Run("create_with_idempotency_key", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      productID,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })

        require.NoError(t, err)
    })

    t.Run("repeat_with_same_key_no_duplicate", func(t *testing.T) {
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

func TestServiceAutoApprovePriceThreshold_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    highPid := uuid.NewString()
    boundaryPid := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{highPid, boundaryPid} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    t.Run("cat_with_high_price_not_auto_approved", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: highPid, UserID: userID, Name: "Кот", Price: 6000,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: highPid})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("cat_with_price_5000_auto_approved", func(t *testing.T) {
        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: boundaryPid, UserID: userID, Name: "Кот", Price: 5000,
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: boundaryPid})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
    })
}

func TestServicePriceChange30Percent_Lifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    jumpPid := uuid.NewString()
    boundaryPid := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        for _, id := range []string{jumpPid, boundaryPid} {
            cleanupProduct(t, ctx, app.DatabaseURL, id)
        }
    })

    t.Run("over_30_percent_resets_to_moderation", func(t *testing.T) {
        require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: jumpPid, UserID: userID, Name: "PriceJumpUp", Price: 1000,
        }))
        require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID: jumpPid, ModeratorID: moderatorID,
        }))

        require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: jumpPid, UserID: userID, Price: 1310,
        }))

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: jumpPid})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("exactly_30_percent_stays_approved", func(t *testing.T) {
        require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: boundaryPid, UserID: userID, Name: "PriceBoundary", Price: 1000,
        }))
        require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID: boundaryPid, ModeratorID: moderatorID,
        }))

        require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: boundaryPid, UserID: userID, Price: 1300,
        }))

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: boundaryPid})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
    })
}

func TestServiceCreateProduct_WhenProductAlreadyExists_ThenErrProductAlreadyExists(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Another",
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestServiceGetProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    _, err = service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUpdateProduct_WhenProductNotFound_ThenErrProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "Tea",
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestServiceUpdateProduct_WhenConcurrentUpdate_ThenConflict(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, app.DatabaseURL, productID)
    })

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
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
                Name:      fmt.Sprintf("Name-%d", idx),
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
}
