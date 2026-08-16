package products_test

import (
    "context"
    "testing"

    "architecture-bricks/contract"

    testhelper "architecture-bricks/acceptance/tests"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

// TestProductServiceLifecycle — интеграционный live-тест жизненного цикла агрегата
// через публичный контракт приложения с реальной БД.
func TestProductServiceLifecycle(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := application.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Coffee",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("get_timestamps", func(t *testing.T) {
        product, err := application.GetProduct(ctx, contract.GetProduct{
            ProductID:         productID,
            IncludeTimestamps: true,
        })

        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })

    t.Run("update_name", func(t *testing.T) {
        err := application.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Tea",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("update_price", func(t *testing.T) {
        err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2500,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, uint64(2500), product.Price)
    })

    t.Run("update_quantity", func(t *testing.T) {
        err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  50,
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, uint64(50), product.Quantity)
    })

    t.Run("approve", func(t *testing.T) {
        err := application.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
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
            ModeratorID: uuid.NewString(),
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
        require.Len(t, history, 6)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, contract.EventProductRejected, history[5].Event)
        require.Equal(t, "Coffee", history[0].Name)
        require.Equal(t, "Tea", history[5].Name)
        require.NotEmpty(t, history[0].ID)
        require.NotEmpty(t, history[5].ID)
        require.Empty(t, history[2].ID, "изменение цены не имеет идентификатора")
        require.Empty(t, history[3].ID, "изменение количества не имеет идентификатора")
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
        require.NotEqual(t, contract.ProductStatusDeleted, product.Status)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("block", func(t *testing.T) {
        err := application.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("unblock", func(t *testing.T) {
        err := application.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)

        product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })
}

// TestProductPendingProducts — интеграционный тест фильтрации товаров, ожидающих модерации.
func TestProductPendingProducts(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{pendingID, approvedID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Coffee"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Tea"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: pendingID, Name: "Coffee", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Tea", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

// TestProductPendingProductsPagination — интеграционный тест пагинации ожидающих товаров.
func TestProductPendingProductsPagination(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{pid1, pid2})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "A"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "B"})
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})

    require.NoError(t, err)
    require.Len(t, products, 1)
}

// TestProductRejectedProducts — интеграционный тест фильтрации отклонённых товаров.
func TestProductRejectedProducts(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    rejectedID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{rejectedID, approvedID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "Coffee"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Tea"})
    require.NoError(t, err)
    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: rejectedID, Name: "Coffee", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Tea", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

// TestProductListProducts — интеграционный тест фильтрации товаров по статусу.
func TestProductListProducts(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{pendingID, approvedID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Coffee"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Tea"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    pending, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})

    require.NoError(t, err)
    require.Contains(t, pending, contract.Product{ID: pendingID, Name: "Coffee", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, pending, contract.Product{ID: approvedID, Name: "Tea", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

    approved, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})

    require.NoError(t, err)
    require.Contains(t, approved, contract.Product{ID: approvedID, Name: "Tea", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, approved, contract.Product{ID: pendingID, Name: "Coffee", UserID: userID, Status: contract.ProductStatusPending})
}

// TestProductSearchProducts — интеграционный тест поиска товаров по названию.
func TestProductSearchProducts(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    searchID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, searchID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: searchID, UserID: userID, Name: "UniqueSearchName"})
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: searchID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

// TestProductListProductsCategory — интеграционный тест фильтрации товаров по категории.
func TestProductListProductsCategory(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    catID := uuid.NewString()
    otherCatID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{catID, otherCatID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: catID, UserID: userID, Name: "Coffee", Category: "Beverages"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "Tea", Category: "Snacks"})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Beverages"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: catID, Name: "Coffee", UserID: userID, Status: contract.ProductStatusPending, Category: "Beverages"})
    require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "Tea", UserID: userID, Status: contract.ProductStatusPending, Category: "Snacks"})
}

// TestProductListProductsPrice — интеграционный тест фильтрации товаров по диапазону цен.
func TestProductListProductsPrice(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    cheapID := uuid.NewString()
    inRangeID := uuid.NewString()
    expensiveID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{cheapID, inRangeID, expensiveID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: inRangeID, UserID: userID, Name: "Mid", Price: 2000})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: inRangeID, Name: "Mid", UserID: userID, Status: contract.ProductStatusPending, Price: 2000})
    require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
    require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

// TestProductListProductsSortByPrice — интеграционный тест сортировки по цене.
func TestProductListProductsSortByPrice(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    lowID := uuid.NewString()
    highID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{lowID, highID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999})
    require.NoError(t, err)

    productsAsc, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})

    require.NoError(t, err)
    require.Contains(t, productsAsc, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
    require.Contains(t, productsAsc, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

// TestProductModerationStatistics — интеграционный тест статистики модерации за период.
func TestProductModerationStatistics(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{approvedID, rejectedID})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "A"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "B"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)
    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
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

// TestProductListProductsCreatedDate — интеграционный тест фильтрации по дате создания.
func TestProductListProductsCreatedDate(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, pid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateFilter"})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, products)
}

// TestProductSearchInDescription — интеграционный тест поиска по описанию.
func TestProductSearchInDescription(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProducts(t, ctx, databaseURL, []string{pid, otherPid})
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "zzqtokenabc match"})
    require.NoError(t, err)
    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "zzqtokenabc", SearchIn: "description"})

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

// TestProductHistoryFilterByEventType — интеграционный тест фильтра истории по типу события.
func TestProductHistoryFilterByEventType(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, pid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "EventFilter"})
    require.NoError(t, err)
    err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{
        ProductID: pid,
        EventType: contract.EventProductCreated,
    })

    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

// TestProductModerationStatisticsByModerator — интеграционный тест разбивки статистики по модераторам.
func TestProductModerationStatisticsByModerator(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, pid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "StatsByMod"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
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

// TestProductHistoryDateRange — интеграционный тест фильтра истории по диапазону дат.
func TestProductHistoryDateRange(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, pid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateRange"})
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{
        ProductID: pid,
        DateFrom:  "2020-01-01",
        DateTo:    "2020-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, history)
}

// TestProductCreateIdempotency — интеграционный тест идемпотентности создания.
func TestProductCreateIdempotency(t *testing.T) {
    t.Parallel()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)

    pid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, pid)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}
