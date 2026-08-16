package products_test

import (
    "context"
    "errors"
    "strconv"
    "sync"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products/tests_common"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func testApplication(t *testing.T, ctx context.Context) contract.Application {
    t.Helper()

    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    return application
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)
    defer func() { _ = conn.Close(ctx) }()

    _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func TestProductLifecycle(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testhelper.TestProductName,
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   testhelper.TestProductName,
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("update", func(t *testing.T) {
        err := application.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })
        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name)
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

    t.Run("history", func(t *testing.T) {
        history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 4)
        for i := range history {
            require.NotEmpty(t, history[i].ID)
            history[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {Event: contract.EventProductCreated, Name: testhelper.TestProductName},
            {Event: contract.EventProductUpdated, Name: "Tea"},
            {Event: contract.EventProductApproved, ModeratorID: moderatorID, Name: "Tea", ApproveReason: contract.ProductApproveReasonModerator},
            {Event: contract.EventProductRejected, ModeratorID: moderatorID, Name: "Tea", RejectionReason: contract.ProductRejectionReasonModerator},
        }, history)
    })

    t.Run("update_resets_moderation", func(t *testing.T) {
        err := application.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Another",
        })
        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
        require.Empty(t, product.RejectionReason)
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
}

func TestProductAutoApproveLifecycle(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    t.Run("create_auto_approved", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Кот",
        })
        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
    })

    t.Run("history", func(t *testing.T) {
        history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, "Кот", history[0].Name)
        require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
        require.Equal(t, "Кот", history[1].Name)
        require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
    })
}

func TestProductCreateAlreadyExists(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestProductGetNotFound(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()

    _, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductUpdateNotFound(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()

    err := application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    uuid.NewString(),
        Name:      "NewName",
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductUpdateAlreadyChanged(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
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

            err := application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      "Name-" + strconv.Itoa(idx),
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
}

func TestPendingProducts(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{pendingProductID, approvedProductID} {
            cleanupProduct(t, ctx, id)
        }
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

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedProductID,
        ModeratorID: uuid.NewString(),
    })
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
}

func TestRejectedProducts(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    rejectedProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{rejectedProductID, approvedProductID} {
            cleanupProduct(t, ctx, id)
        }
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

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   rejectedProductID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedProductID,
        ModeratorID: uuid.NewString(),
    })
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

func TestProductCreateWithCategory(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Categorized",
        Category:  "Drinks",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Drinks", product.Category)
}

func TestProductCreateWithPrice(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Priced",
        Price:     100,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(100), product.Price)
}

func TestProductCreateWithQuantity(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Stocked",
        Quantity:  5,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(5), product.Quantity)
}

func TestProductUpdatePrice(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "PriceUpdate",
    })
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     2500,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(2500), product.Price)
}

func TestProductUpdateQuantity(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "QuantityUpdate",
    })
    require.NoError(t, err)

    err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    userID,
        Quantity:  50,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(50), product.Quantity)
}

func TestProductQuantityHistory(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "LowStock",
        Quantity:  100,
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

func TestProductPriceHistory(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

func TestProductBlock(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "ToBlock",
    })
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)
}

func TestProductUnblock(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "ToUnblock",
    })
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.UnblockProduct(ctx, contract.UnblockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestSearchProductsByName(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()
    uniqueName := "exclusivezz" + uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      uniqueName,
    })
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "exclusivezz"})
    require.NoError(t, err)

    require.Contains(t, products, contract.Product{
        ID:     productID,
        Name:   uniqueName,
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
}

func TestListProductsByCategory(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    catProductID := uuid.NewString()
    otherProductID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{catProductID, otherProductID} {
            cleanupProduct(t, ctx, id)
        }
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: catProductID,
        UserID:    userID,
        Name:      "CategoryFilter",
        Category:  "Drinks",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: otherProductID,
        UserID:    userID,
        Name:      "OtherCategory",
        Category:  "Food",
    })
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
    require.NoError(t, err)

    require.Contains(t, products, contract.Product{
        ID:       catProductID,
        Name:     "CategoryFilter",
        UserID:   userID,
        Status:   contract.ProductStatusPending,
        Category: "Drinks",
    })
    require.NotContains(t, products, contract.Product{
        ID:       otherProductID,
        Name:     "OtherCategory",
        UserID:   userID,
        Status:   contract.ProductStatusPending,
        Category: "Food",
    })
}

func TestListProductsByPriceRange(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    inRangeID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{cheapID, expensiveID, inRangeID} {
            cleanupProduct(t, ctx, id)
        }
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

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: inRangeID,
        UserID:    userID,
        Name:      "InRange",
        Price:     2000,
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
    require.Contains(t, products, contract.Product{
        ID:     inRangeID,
        Name:   "InRange",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  2000,
    })
}

func TestListProductsSortByPrice(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{lowPriceID, highPriceID} {
            cleanupProduct(t, ctx, id)
        }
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

    products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
    require.NoError(t, err)

    require.Contains(t, products, contract.Product{
        ID:     lowPriceID,
        Name:   "LowPrice",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  100,
    })
    require.Contains(t, products, contract.Product{
        ID:     highPriceID,
        Name:   "HighPrice",
        UserID: userID,
        Status: contract.ProductStatusPending,
        Price:  9999,
    })
}

func TestModerationStatistics(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{approvedID, rejectedID} {
            cleanupProduct(t, ctx, id)
        }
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

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   rejectedID,
        ModeratorID: uuid.NewString(),
    })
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
}

func TestProductCreateWithDescription(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    desc := "Freshly brewed coffee beans"

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "Described",
        Description: desc,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, desc, product.Description)
}

func TestProductExtendedUpdate(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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
    newQuantity := uint64(7)
    newDescription := "Desc"

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Updated",
        NewCategory:    &newCategory,
        NewPrice:       &newPrice,
        NewQuantity:    &newQuantity,
        NewDescription: &newDescription,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Updated", product.Name)
    require.Equal(t, "Food", product.Category)
    require.Equal(t, uint64(2500), product.Price)
    require.Equal(t, uint64(7), product.Quantity)
    require.Equal(t, "Desc", product.Description)
}

func TestProductGetTimestamps(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

    without, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Empty(t, without.CreatedAt)
}

func TestPendingProductsPagination(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{pid1, pid2} {
            cleanupProduct(t, ctx, id)
        }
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

func TestListProductsByCreatedDate(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

func TestSearchProductsInDescription(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    otherID := uuid.NewString()
    userID := uuid.NewString()
    uniqueDesc := "exclusivezz" + uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{productID, otherID} {
            cleanupProduct(t, ctx, id)
        }
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "excl",
        Description: uniqueDesc,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   otherID,
        UserID:      userID,
        Name:        "excl2",
        Description: "different content",
    })
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{
        Query:    "exclusivezz",
        SearchIn: "description",
    })
    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, productID, products[0].ID)
}

func TestProductHistoryFilterByEventType(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

func TestProductBlockWithReason(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductBlocked, history[1].Event)
    require.Equal(t, "Violates policy", history[1].Reason)
}

func TestProductBlockDeleted(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "BlockDeleted",
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })

    require.Error(t, err)
}

func TestProductDeleteWithReason(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductDeleted, history[1].Event)
    require.Equal(t, "No longer needed", history[1].Reason)
}

func TestProductDeleteBlocked(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "DeleteBlocked",
    })
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
        UserID:    userID,
    })

    require.Error(t, err)
}

func TestModerationStatisticsByModerator(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "StatsByMod",
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{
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

func TestProductHistoryDateRange(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

func TestProductCreateIdempotency(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()
    idemKey := "excl-" + uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: idemKey,
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: idemKey,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}

func TestProductAutoApproveHighPrice(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Кот",
        Price:     6000,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
}

func TestProductRejectAgainShortReason(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

func TestProductPriceJumpModeration(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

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

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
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

func TestProductAutoRejectKeyword(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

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

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
}

func TestProductApproveCustomReason(t *testing.T) {    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "CustomApprove",
    })
    require.NoError(t, err)

    customReason := "All looks good"

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      customReason,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusApproved, product.Status)
    require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
}

func TestProductRejectCustomReason(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "CustomReject",
    })
    require.NoError(t, err)

    customReason := "Wrong category"

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      customReason,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
}

func TestListProductsByStatus(t *testing.T) {
    ctx := context.Background()
    application := testApplication(t, ctx)

    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        for _, id := range []string{pendingProductID, approvedProductID} {
            cleanupProduct(t, ctx, id)
        }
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

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   approvedProductID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    pending, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
    require.NoError(t, err)
    require.Contains(t, pending, contract.Product{
        ID:     pendingProductID,
        Name:   "PendingFilter",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
    require.NotContains(t, pending, contract.Product{
        ID:            approvedProductID,
        Name:          "ApprovedFilter",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })

    approved, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
    require.NoError(t, err)
    require.Contains(t, approved, contract.Product{
        ID:            approvedProductID,
        Name:          "ApprovedFilter",
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonModerator,
    })
    require.NotContains(t, approved, contract.Product{
        ID:     pendingProductID,
        Name:   "PendingFilter",
        UserID: userID,
        Status: contract.ProductStatusPending,
    })
}
