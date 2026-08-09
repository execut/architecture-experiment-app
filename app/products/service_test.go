package products_test

import (
    "context"
    "errors"
    "strconv"
    "sync"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func TestProductServiceLifecycle(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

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

    t.Run("update_name", func(t *testing.T) {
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

        history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 3)
        require.Equal(t, contract.EventProductApproved, history[2].Event)
        require.Equal(t, contract.ProductApproveReasonModerator, history[2].ApproveReason)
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
            {Event: contract.EventProductCreated, Name: "Coffee"},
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
}

func TestProductServiceGetWhenNotFoundThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    _, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductServiceUpdateWhenNotFoundThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "NewName",
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductServiceApproveWhenNotFoundThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   uuid.NewString(),
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductServiceRejectWhenNotFoundThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   uuid.NewString(),
        ModeratorID: uuid.NewString(),
    })

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestProductServiceAutoApprove(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Кот",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusApproved, product.Status)
    require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, "Кот", history[0].Name)
    require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
    require.Equal(t, "Кот", history[1].Name)
    require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
}

func TestProductServiceUpdateApprovedNameReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Old",
    })
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "New",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
    require.Equal(t, "New", product.Name)
}

func TestProductServiceApproveCustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomApprove"})
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "All looks good",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusApproved, product.Status)
    require.Equal(t, contract.ProductApproveReason("All looks good"), product.ApproveReason)
}

func TestProductServiceRejectCustomReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomReject"})
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
        Reason:      "Wrong category",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
}

func TestProductServiceCreateWithCategory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Categorized",
        Category:  "Food",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Food", product.Category)
}

func TestProductServiceCreateWithPrice(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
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

func TestProductServiceCreateWithQuantity(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Stocked",
        Quantity:  50,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(50), product.Quantity)
}

func TestProductServiceUpdatePrice(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceUpdate"})
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2500})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(2500), product.Price)
}

func TestProductServiceUpdateQuantity(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityUpdate"})
    require.NoError(t, err)

    err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 50})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, uint64(50), product.Quantity)
}

func TestProductServiceLowStockNotification(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:         productID,
        UserID:            userID,
        Name:              "LowStock",
        Quantity:          100,
        LowStockThreshold: 10,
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

func TestProductServicePriceChangeHistory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceHistory"})
    require.NoError(t, err)

    err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2000})
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event: contract.EventProductPriceChanged,
        Price: 2000,
    })
}

func TestProductServiceHistoryFilterByEventType(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "EventFilter"})
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, EventType: contract.EventProductCreated})
    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestProductServiceHistoryFilterByDateRange(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateRange"})
    require.NoError(t, err)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, DateFrom: "2020-01-01", DateTo: "2020-12-31"})
    require.NoError(t, err)
    require.Empty(t, history)
}

func TestProductServiceBlock(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToBlock"})
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)
}

func TestProductServiceBlockWithReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockWithReason"})
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Violates policy"})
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

func TestProductServiceUnblock(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToUnblock"})
    require.NoError(t, err)

    err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
}

func TestProductServiceSearchByName(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"})
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestProductServiceListByCategory(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    catFilterID := uuid.NewString()
    otherCatID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{catFilterID, otherCatID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: catFilterID, UserID: userID, Name: "CategoryFilter", Category: "Food"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "OtherCategory", Category: "Drinks"})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Food"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
    require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
}

func TestProductServiceListByPriceRange(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{cheapID, expensiveID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
    require.NoError(t, err)
    require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
    require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestProductServiceListSortedByPrice(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{lowPriceID, highPriceID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: lowPriceID, UserID: userID, Name: "LowPrice", Price: 100})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: highPriceID, UserID: userID, Name: "HighPrice", Price: 9999})
    require.NoError(t, err)

    productsAsc, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
    require.NoError(t, err)
    require.Contains(t, productsAsc, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
    require.Contains(t, productsAsc, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestProductServiceListByCreatedDate(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateFilter"})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{CreatedFrom: "2099-01-01", CreatedTo: "2099-12-31"})
    require.NoError(t, err)
    require.Empty(t, products)
}

func TestProductServiceListSortedByCreatedAt(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    oldProductID := uuid.NewString()
    newProductID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{oldProductID, newProductID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: oldProductID, UserID: userID, Name: "OldProduct"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: newProductID, UserID: userID, Name: "NewProduct"})
    require.NoError(t, err)

    products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: oldProductID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
    require.Contains(t, products, contract.Product{ID: newProductID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
}

func TestProductServiceModerationStatistics(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{approvedID, rejectedID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
    require.NoError(t, err)
    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{DateFrom: "2024-01-01", DateTo: "2030-12-31"})
    require.NoError(t, err)
    require.NotEmpty(t, stats.PeriodStart)
    require.NotEmpty(t, stats.PeriodEnd)
    require.GreaterOrEqual(t, stats.TotalCreated, uint64(2))
    require.GreaterOrEqual(t, stats.TotalApproved, uint64(1))
    require.GreaterOrEqual(t, stats.TotalRejected, uint64(1))
}

func TestProductServiceCreateWithDescription(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    desc := "Freshly brewed coffee beans"

    err = application.CreateProduct(ctx, contract.CreateProduct{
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

func TestProductServiceExtendedUpdate(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ExtendedUpdate"})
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

func TestProductServiceGetWithTimestamps(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Timestamps"})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID, IncludeTimestamps: true})
    require.NoError(t, err)
    require.NotEmpty(t, product.CreatedAt)
    require.NotEmpty(t, product.UpdatedAt)
}

func TestProductServiceSearchByDescription(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pid, otherPid})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
    require.NoError(t, err)

    products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})
    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestProductServiceModerationStatisticsByModerator(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"})
    require.NoError(t, err)

    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
    require.NoError(t, err)

    stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{DateFrom: "2024-01-01", DateTo: "2030-12-31"})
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

func TestProductServiceCreateIdempotency(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: "key-42",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: "key-42",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}

func TestProductServiceUpdateRejectedNameReturnsToPending(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Old",
    })
    require.NoError(t, err)

    err = application.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: uuid.NewString(),
    })
    require.NoError(t, err)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "New",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.RejectionReason)
    require.Equal(t, "New", product.Name)
}

func TestProductServicePendingProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pendingID, approvedID, rejectedID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Pending"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Approved list"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "Rejected list"})
    require.NoError(t, err)
    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestProductServicePendingPagination(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pid1, pid2})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
    require.NoError(t, err)

    products, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
    require.NoError(t, err)
    require.Len(t, products, 1)
}

func TestProductServiceRejectedProducts(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    rejectedID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{rejectedID, approvedID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "RejectedList"})
    require.NoError(t, err)
    err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedList"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestProductServiceListProductsByStatus(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProducts(t, ctx, []string{pendingID, approvedID})
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "PendingFilter"})
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedFilter"})
    require.NoError(t, err)
    err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
    require.NoError(t, err)

    pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
    require.NoError(t, err)
    require.Contains(t, pendingProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, pendingProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

    approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
    require.NoError(t, err)
    require.Contains(t, approvedProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, approvedProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestProductServiceNameSpacesNormalized(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "  Coffee  ",
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Coffee", product.Name)

    err = application.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "  Green   Tea  ",
    })
    require.NoError(t, err)

    product, err = application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Green Tea", product.Name)
}

func TestProductServiceDelete(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "ToDelete",
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{
        ProductID: productID,
        UserID:    userID,
    })
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusDeleted, product.Status)
}

func TestProductServiceDeleteWithReason(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteReason"})
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID, Reason: "No longer needed"})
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

func TestProductServiceRestore(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "ToRestore",
    })
    require.NoError(t, err)

    err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    err = application.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestProductServiceUpdateWhenConflictThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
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
    require.Equal(t, goroutines, successCount+conflictCount)
}

func TestProductServiceCreateWhenAlreadyExistsThenError(t *testing.T) {
    t.Parallel()

    ctx := context.Background()
    application, err := app.NewApplication(ctx)
    require.NoError(t, err)

    productID := uuid.NewString()
    userID := uuid.NewString()

    t.Cleanup(func() {
        cleanupProduct(t, ctx, productID)
    })

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
    })
    require.NoError(t, err)

    err = application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Another",
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
    require.NoError(t, err)

    _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    require.NoError(t, err)
}

func cleanupProducts(t *testing.T, ctx context.Context, productIDs []string) {
    t.Helper()

    conn, err := pgx.Connect(ctx, app.DatabaseURL)
    require.NoError(t, err)

    for _, productID := range productIDs {
        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)

        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    }
}
