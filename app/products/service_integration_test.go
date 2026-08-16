package products_test

import (
    "context"
    "strconv"
    "sync"
    "testing"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID:         productID,
            UserID:            userID,
            Name:              testProductName,
            Category:          testCategory,
            Price:             testPrice,
            Quantity:          testQuantity,
            LowStockThreshold: testLowStockThreshold,
            Description:       testDescription,
        })

        require.NoError(t, err)
    })

    t.Run("history_after_create", func(t *testing.T) {
        rows, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, rows, 1)
        require.Equal(t, contract.EventProductCreated, rows[0].Event)
        require.Equal(t, testProductName, rows[0].Name)
    })

    t.Run("get", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:                productID,
            UserID:            userID,
            Name:              testProductName,
            Status:            contract.ProductStatusPending,
            Category:          testCategory,
            Price:             testPrice,
            Quantity:          testQuantity,
            LowStockThreshold: testLowStockThreshold,
            Description:       testDescription,
        }, product)
    })

    t.Run("update", func(t *testing.T) {
        err := application.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testUpdatedName,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:                productID,
            UserID:            userID,
            Name:              testUpdatedName,
            Status:            contract.ProductStatusPending,
            Category:          testCategory,
            Price:             testPrice,
            Quantity:          testQuantity,
            LowStockThreshold: testLowStockThreshold,
            Description:       testDescription,
        }, product)
    })

    t.Run("update_price", func(t *testing.T) {
        err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     testUpdatedPrice,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, testUpdatedPrice, product.Price)
    })

    t.Run("update_quantity", func(t *testing.T) {
        err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  testUpdatedQuantity,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, testUpdatedQuantity, product.Quantity)
    })

    t.Run("approve", func(t *testing.T) {
        err := application.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
    })

    t.Run("reject", func(t *testing.T) {
        err := application.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
    })

    t.Run("history_after_reject", func(t *testing.T) {
        rows, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, rows, 6)
        for i := range rows {
            if rows[i].Event != contract.EventProductQuantityChanged && rows[i].Event != contract.EventProductPriceChanged {
                require.NotEmpty(t, rows[i].ID)
            }
            rows[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {
                Event: contract.EventProductCreated,
                Name:  testProductName,
            },
            {
                Event: contract.EventProductUpdated,
                Name:  testUpdatedName,
            },
            {
                Event: contract.EventProductPriceChanged,
                Price: testUpdatedPrice,
            },
            {
                Event:    contract.EventProductQuantityChanged,
                Quantity: testUpdatedQuantity,
            },
            {
                Event:         contract.EventProductApproved,
                ModeratorID:   moderatorID,
                Name:          testUpdatedName,
                ApproveReason: contract.ProductApproveReasonModerator,
            },
            {
                Event:           contract.EventProductRejected,
                ModeratorID:     moderatorID,
                Name:            testUpdatedName,
                RejectionReason: contract.ProductRejectionReasonModerator,
            },
        }, rows)
    })

    t.Run("delete", func(t *testing.T) {
        err := application.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("restore", func(t *testing.T) {
        err := application.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: productID,
            UserID:    userID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("block", func(t *testing.T) {
        err := application.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("unblock", func(t *testing.T) {
        err := application.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
    })
}

func TestProductHistoryInvalidID(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)

    _, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestBlockProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.BlockProduct(ctx, contract.BlockProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUnblockProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.UnblockProduct(ctx, contract.UnblockProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestRestoreProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.RestoreProduct(ctx, contract.RestoreProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProductPriceNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        Price:     2500,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProductQuantityNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
        ProductID: productID,
        Quantity:  50,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestDeleteProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestGetProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    _, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        Name:      "NewName",
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestApproveProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestPendingProductsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, pendingProductID)
        cleanupProduct(t, ctx, approvedProductID)
        cleanupProduct(t, ctx, rejectedProductID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pendingProductID,
        UserID:    userID,
        Name:      "Pending",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedProductID,
        UserID:    userID,
        Name:      "Approved list",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: rejectedProductID,
        UserID:    userID,
        Name:      "Rejected list",
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{
        ID:     pendingProductID,
        Name:   "Pending",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
    require.NotContains(t, products, contract.Product{
        ID:            approvedProductID,
        Name:          "Approved list",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })
    require.NotContains(t, products, contract.Product{
        ID:              rejectedProductID,
        Name:            "Rejected list",
        UserID:          userID,
        Status:          contract.ProductStatusRejected,
        RejectionReason: contract.ProductRejectionReasonModerator,
    })
}

func TestRejectedProductsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, rejectedProductID)
        cleanupProduct(t, ctx, approvedProductID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: rejectedProductID,
        UserID:    userID,
        Name:      "RejectedList",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedProductID,
        UserID:    userID,
        Name:      "ApprovedList",
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{
        ID:              rejectedProductID,
        Name:            "RejectedList",
        UserID:          userID,
        Status:          contract.ProductStatusRejected,
        RejectionReason: contract.ProductRejectionReasonModerator,
    })
    require.NotContains(t, products, contract.Product{
        ID:            approvedProductID,
        Name:          "ApprovedList",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })
}

func TestListProductsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, pendingProductID)
        cleanupProduct(t, ctx, approvedProductID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pendingProductID,
        UserID:    userID,
        Name:      "PendingFilter",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedProductID,
        UserID:    userID,
        Name:      "ApprovedFilter",
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})

    require.NoError(t, err)
    require.Contains(t, pendingProducts, contract.Product{
        ID:     pendingProductID,
        Name:   "PendingFilter",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
    require.NotContains(t, pendingProducts, contract.Product{
        ID:            approvedProductID,
        Name:          "ApprovedFilter",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })

    approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})

    require.NoError(t, err)
    require.Contains(t, approvedProducts, contract.Product{
        ID:            approvedProductID,
        Name:          "ApprovedFilter",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })
    require.NotContains(t, approvedProducts, contract.Product{
        ID:     pendingProductID,
        Name:   "PendingFilter",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
}

func TestLowStockNotification(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:         productID,
        UserID:            userID,
        Name:              "LowStock",
        Quantity:          testQuantity,
        LowStockThreshold: testLowStockThreshold,
    })
    require.NoError(t, err)

    err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    userID,
        Quantity:  5,
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event:    contract.EventProductQuantityChanged,
        Quantity: 5,
    })
}

func TestPriceChangeHistory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "PriceHistory",
    })
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     2000,
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event: contract.EventProductPriceChanged,
        Price: 2000,
    })
}

func TestQuantityChangeHistory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "QuantityHistory",
    })
    require.NoError(t, err)

    err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    userID,
        Quantity:  75,
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event:    contract.EventProductQuantityChanged,
        Quantity: 75,
    })
}

func TestFullProductHistory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "FullHistory",
    })
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "FullHistoryUpdated",
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.GreaterOrEqual(t, len(history), 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, contract.EventProductUpdated, history[1].Event)
}

func TestSearchProductsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "UniqueSearchName",
    })
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{
        ID:     productID,
        Name:   "UniqueSearchName",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
}

func TestListProductsByCategoryIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    catFilterID := uuid.NewString()
    otherCatID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, catFilterID)
        cleanupProduct(t, ctx, otherCatID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: catFilterID,
        UserID:    userID,
        Name:      "CategoryFilter",
        Category:  testCategory,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: otherCatID,
        UserID:    userID,
        Name:      "OtherCategory",
        Category:  testOtherCategory,
    })
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{Category: testCategory})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{
        ID:       catFilterID,
        Name:     "CategoryFilter",
        UserID:   userID,
        Status:   contract.ProductStatusPending,
        Category: testCategory,
    })
    require.NotContains(t, products, contract.Product{
        ID:       otherCatID,
        Name:     "OtherCategory",
        UserID:   userID,
        Status:   contract.ProductStatusPending,
        Category: testOtherCategory,
    })
}

func TestListProductsByPriceRangeIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, cheapID)
        cleanupProduct(t, ctx, expensiveID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: cheapID,
        UserID:    userID,
        Name:      "Cheap",
        Price:     500,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: expensiveID,
        UserID:    userID,
        Name:      "Expensive",
        Price:     5000,
    })
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

    require.NoError(t, err)
    require.NotContains(t, products, contract.Product{
        ID:     cheapID,
        Name:   "Cheap",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  500,
    })
    require.NotContains(t, products, contract.Product{
        ID:     expensiveID,
        Name:   "Expensive",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  5000,
    })
}

func TestListProductsSortByPriceIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, lowPriceID)
        cleanupProduct(t, ctx, highPriceID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: lowPriceID,
        UserID:    userID,
        Name:      "LowPrice",
        Price:     100,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: highPriceID,
        UserID:    userID,
        Name:      "HighPrice",
        Price:     9999,
    })
    require.NoError(t, err)

    productsAsc, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})

    require.NoError(t, err)
    require.Contains(t, productsAsc, contract.Product{
        ID:     lowPriceID,
        Name:   "LowPrice",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  100,
    })
    require.Contains(t, productsAsc, contract.Product{
        ID:     highPriceID,
        Name:   "HighPrice",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  9999,
    })
}

func TestListProductsSortByCreatedAtIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    oldProductID := uuid.NewString()
    newProductID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, oldProductID)
        cleanupProduct(t, ctx, newProductID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: oldProductID,
        UserID:    userID,
        Name:      "OldProduct",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: newProductID,
        UserID:    userID,
        Name:      "NewProduct",
    })
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{
        ID:     oldProductID,
        Name:   "OldProduct",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
    require.Contains(t, products, contract.Product{
        ID:     newProductID,
        Name:   "NewProduct",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
}

func TestModerationStatisticsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, approvedID)
        cleanupProduct(t, ctx, rejectedID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: approvedID,
        UserID:    userID,
        Name:      "StatsApproved",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: rejectedID,
        UserID:    userID,
        Name:      "StatsRejected",
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
    require.NoError(t, err)

    stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{
        DateFrom: "2024-01-01",
        DateTo:   "2030-12-31",
    })

    require.NoError(t, err)
    require.NotEmpty(t, stats.PeriodStart)
    require.NotEmpty(t, stats.PeriodEnd)
    require.GreaterOrEqual(t, stats.TotalCreated, uint64(2))
    require.GreaterOrEqual(t, stats.TotalApproved, uint64(1))
    require.GreaterOrEqual(t, stats.TotalRejected, uint64(1))

    found := false
    for _, m := range stats.ByModerator {
        if m.ModeratorID == moderatorID {
            require.GreaterOrEqual(t, m.TotalApproved, uint64(1))
            found = true
        }
    }
    require.True(t, found)
}

func TestUpdateProductExtendedIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "ExtendedUpdate",
    })
    require.NoError(t, err)

    newCategory := "Food"
    newPrice := uint64(2500)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "Updated",
        NewCategory: &newCategory,
        NewPrice:    &newPrice,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, "Updated", product.Name)
    require.Equal(t, "Food", product.Category)
    require.Equal(t, uint64(2500), product.Price)
}

func TestUpdateProductPriceExceededIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "PriceCap",
    })
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     10_000_001,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
}

func TestGetProductTimestampsIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Timestamps",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{
        ProductID:         productID,
        IncludeTimestamps: true,
    })

    require.NoError(t, err)
    require.NotEmpty(t, product.CreatedAt)
    require.NotEmpty(t, product.UpdatedAt)
}

func TestPendingProductsPaginationIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, pid1)
        cleanupProduct(t, ctx, pid2)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid1,
        UserID:    userID,
        Name:      "Pagination1",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid2,
        UserID:    userID,
        Name:      "Pagination2",
    })
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{
        Page:  1,
        Limit: 1,
    })

    require.NoError(t, err)
    require.Len(t, products, 1)
}

func TestListProductsByCreatedDateIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "DateFilter",
    })
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, products)
}

func TestSearchProductsByDescriptionIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    pid := uuid.NewString()
    otherPid := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, pid)
        cleanupProduct(t, ctx, otherPid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   pid,
        UserID:      userID,
        Name:        "SearchDesc",
        Description: "This is a gorilla description",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   otherPid,
        UserID:      userID,
        Name:        "OtherProduct",
        Description: "Some other description",
    })
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{
        Query:    "gorilla",
        SearchIn: "description",
    })

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestSearchProductsCaseInsensitiveIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, pid1)
        cleanupProduct(t, ctx, pid2)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid1,
        UserID:    userID,
        Name:      "GorillaBanana",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid2,
        UserID:    userID,
        Name:      "OtherProduct",
    })
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{
        Query: "gorillabanana",
    })

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Contains(t, products[0].ID, pid1)
}

func TestProductHistoryByEventTypeIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "EventFilter",
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
        UserID:    userID,
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        EventType: contract.EventProductCreated,
    })

    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestBlockProductWithReasonIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "BlockWithReason",
    })
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Violates policy",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductBlocked, history[1].Event)
    require.Equal(t, "Violates policy", history[1].Reason)
}

func TestDeleteProductWithReasonIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "DeleteReason",
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
        UserID:    userID,
        Reason:    "No longer needed",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusDeleted, product.Status)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductDeleted, history[1].Event)
    require.Equal(t, "No longer needed", history[1].Reason)
}

func TestProductHistoryDateRangeIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "DateRange",
    })
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        DateFrom:  "2020-01-01",
        DateTo:    "2020-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, history)
}

func TestCreateProductIdempotencyIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: "gorilla-key-42",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: "gorilla-key-42",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}

func TestAutoApprovePriceLimitIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    userID := uuid.NewString()
    highPriceID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, highPriceID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: highPriceID,
        UserID:    userID,
        Name:      "Кот",
        Price:     6000,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: highPriceID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
}

func TestRejectAgainShortReasonIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "RejectAgainShort",
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Первое отклонение с причиной",
    })
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "RejectAgainShortFixed",
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Второе отклонение коротко",
    })

    require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
}

func TestRejectAgainLongReasonIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "RejectAgainFifty",
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Первое отклонение с причиной",
    })
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "RejectAgainFiftyFixed",
    })
    require.NoError(t, err)

    longReason := "Причина отклонения должна содержать не менее пятидесяти символов."

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      longReason,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReason(longReason), product.RejectionReason)
}

func TestUpdateProductPriceModerationIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "PriceJumpUp",
        Price:     1000,
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     1310,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
}

func TestFraudulentDescriptionIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "FreeKeyword",
        Description: "Получите подарок бесплатно при покупке",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()})
    require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
}

func TestUpdateProductFraudulentDescriptionIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "UpdateToFreeKeyword",
        Price:     1000,
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    fraudulentDescription := "Обновлённое описание: бесплатно"

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "UpdateToFreeKeyword",
        NewDescription: &fraudulentDescription,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
}

func TestRejectProductNotFound(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.RejectProduct(ctx, contract.RejectProduct{
        ProductID: productID,
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestCreateProductAutoApproveIntegration(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Кот",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.Product{
        ID:            productID,
        UserID:        userID,
        Name:          "Кот",
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonAuto,
    }, product)

    rows, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Len(t, rows, 2)
    require.Equal(t, contract.EventProductCreated, rows[0].Event)
    require.Equal(t, contract.EventProductAutoApproved, rows[1].Event)
    require.Equal(t, contract.ProductApproveReasonAuto, rows[1].ApproveReason)
}

func TestUpdateProductAlreadyChanged(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    const goroutines = 10
    var wg sync.WaitGroup
    conflictCount := 0
    var mu sync.Mutex

    for i := range goroutines {
        wg.Add(1)
        go func(idx int) {
            defer wg.Done()

            err := application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      testUpdatedName + "-" + strconv.Itoa(idx),
            })

            if err != nil {
                require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)

                mu.Lock()
                conflictCount++
                mu.Unlock()
            }
        }(i)
    }

    wg.Wait()

    require.GreaterOrEqual(t, conflictCount, 1)
}

func TestCreateProductAlreadyExists(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    waitDB(t, ctx)
    application := newTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testProductName,
    })
    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}
