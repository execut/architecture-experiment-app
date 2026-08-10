package products_test

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "sync"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/stretchr/testify/require"
)

func TestServiceLifecycle(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    t.Run("create", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.NoError(t, err)
    })

    t.Run("get", func(t *testing.T) {
        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            Name:   "Coffee",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("update_name", func(t *testing.T) {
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

    t.Run("approve", func(t *testing.T) {
        moderatorID := uuid.NewString()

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

    t.Run("reject", func(t *testing.T) {
        moderatorID := uuid.NewString()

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

    t.Run("history", func(t *testing.T) {
        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, history, 4)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, "Coffee", history[0].Name)
        require.Equal(t, contract.EventProductUpdated, history[1].Event)
        require.Equal(t, "Tea", history[1].Name)
        require.Equal(t, contract.EventProductApproved, history[2].Event)
        require.Equal(t, contract.ProductApproveReasonModerator, history[2].ApproveReason)
        require.Equal(t, contract.EventProductRejected, history[3].Event)
        require.Equal(t, contract.ProductRejectionReasonModerator, history[3].RejectionReason)
    })

    t.Run("delete", func(t *testing.T) {
        err := service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("restore", func(t *testing.T) {
        err := service.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })
}

func TestCreateProductAutoApprove(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    for _, name := range []string{"Кот", "Собака"} {
        name := name
        t.Run(name, func(t *testing.T) {
            productID := uuid.NewString()
            cleanupProduct(t, ctx, productID)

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

func TestUpdateApprovedProductResetsModeration(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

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
}

func TestUpdateRejectedProductResetsModeration(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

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
}

func TestPendingProducts(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    cleanupProduct(t, ctx, pendingID)
    cleanupProduct(t, ctx, approvedID)
    cleanupProduct(t, ctx, rejectedID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Pending"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Approved list"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "Rejected list"}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID}))

    products, err := service.PendingProducts(ctx, contract.PendingProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestProductNameWhitespaceNormalization(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "  Coffee  ",
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Coffee", product.Name)

    err = service.UpdateProduct(ctx, contract.UpdateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "  Green   Tea  ",
    })
    require.NoError(t, err)

    product, err = service.GetProduct(ctx, contract.GetProduct{ProductID: productID})
    require.NoError(t, err)
    require.Equal(t, "Green Tea", product.Name)
}

func TestRejectedProducts(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    rejectedID := uuid.NewString()
    approvedID := uuid.NewString()
    cleanupProduct(t, ctx, rejectedID)
    cleanupProduct(t, ctx, approvedID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "RejectedList"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedList"}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID}))

    products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestListProductsByStatus(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    pendingID := uuid.NewString()
    approvedID := uuid.NewString()
    cleanupProduct(t, ctx, pendingID)
    cleanupProduct(t, ctx, approvedID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "PendingFilter"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedFilter"}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID}))

    pendingProducts, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})

    require.NoError(t, err)
    require.Contains(t, pendingProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    require.NotContains(t, pendingProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

    approvedProducts, err := service.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})

    require.NoError(t, err)
    require.Contains(t, approvedProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    require.NotContains(t, approvedProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestApproveProductCustomReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "CustomApprove",
    })
    require.NoError(t, err)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      "All looks good",
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusApproved, product.Status)
    require.Equal(t, contract.ProductApproveReason("All looks good"), product.ApproveReason)
}

func TestRejectProductCustomReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "CustomReject",
    })
    require.NoError(t, err)

    err = service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      "Wrong category",
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
}

func TestCreateProductWithCategory(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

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
}

func TestCreateProductWithPrice(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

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
}

func TestCreateProductWithQuantity(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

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
}

func TestUpdateProductPrice(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceUpdate"}))

    err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     2500,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, uint64(2500), product.Price)
}

func TestUpdateProductQuantity(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityUpdate"}))

    err := service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
        ProductID: productID,
        UserID:    userID,
        Quantity:  50,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, uint64(50), product.Quantity)
}

func TestQuantityBelowThresholdRecordsEvent(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:         productID,
        UserID:            userID,
        Name:              "LowStock",
        Quantity:          100,
        LowStockThreshold: 10,
    })
    require.NoError(t, err)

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
}

func TestPriceChangeHistory(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceHistory"}))
    require.NoError(t, service.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2000}))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event: contract.EventProductPriceChanged,
        Price: 2000,
    })
}

func TestQuantityChangeHistory(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityHistory"}))
    require.NoError(t, service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 75}))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Contains(t, history, contract.ProductHistoryRow{
        Event:    contract.EventProductQuantityChanged,
        Quantity: 75,
    })
}

func TestFullProductHistory(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "FullHistory"}))
    require.NoError(t, service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "FullHistoryUpdated"}))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.GreaterOrEqual(t, len(history), 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, contract.EventProductUpdated, history[1].Event)
}

func TestBlockProduct(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToBlock"}))

    err := service.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)
}

func TestUnblockProduct(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToUnblock"}))
    require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID}))

    err := service.UnblockProduct(ctx, contract.UnblockProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
}

func TestSearchProductsByName(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"}))

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestListProductsByCategory(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    catFilterID := uuid.NewString()
    otherCatID := uuid.NewString()
    cleanupProduct(t, ctx, catFilterID)
    cleanupProduct(t, ctx, otherCatID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: catFilterID, UserID: userID, Name: "CategoryFilter", Category: "Drinks"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "OtherCategory", Category: "Food"}))

    products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
    require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
}

func TestListProductsByPriceRange(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    cleanupProduct(t, ctx, cheapID)
    cleanupProduct(t, ctx, expensiveID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000}))

    products, err := service.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

    require.NoError(t, err)
    require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
    require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestListProductsSortByPrice(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    cleanupProduct(t, ctx, lowPriceID)
    cleanupProduct(t, ctx, highPriceID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: lowPriceID, UserID: userID, Name: "LowPrice", Price: 100}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: highPriceID, UserID: userID, Name: "HighPrice", Price: 9999}))

    products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
    require.Contains(t, products, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestListProductsSortByCreatedAt(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    oldID := uuid.NewString()
    newID := uuid.NewString()
    cleanupProduct(t, ctx, oldID)
    cleanupProduct(t, ctx, newID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: oldID, UserID: userID, Name: "OldProduct"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: newID, UserID: userID, Name: "NewProduct"}))

    products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

    require.NoError(t, err)
    require.Contains(t, products, contract.Product{ID: oldID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
    require.Contains(t, products, contract.Product{ID: newID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
}

func TestModerationStatistics(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    approvedID := uuid.NewString()
    rejectedID := uuid.NewString()
    cleanupProduct(t, ctx, approvedID)
    cleanupProduct(t, ctx, rejectedID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID}))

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

func TestCreateProductRequirePriceQuantity(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    pid := uuid.NewString()
    cleanupProduct(t, ctx, pid)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:            pid,
        UserID:               userID,
        Name:                 "NoPrice",
        RequirePriceQuantity: true,
        Price:                0,
        Quantity:             100,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceRequired)
}

func TestCreateProductNameTooLong(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    pid := uuid.NewString()
    userID := uuid.NewString()

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: pid,
        UserID:    userID,
        Name:      "A" + strings.Repeat("a", 200),
    })

    require.ErrorIs(t, err, contract.ErrProductNameTooLong)
}

func TestCreateProductWithDescription(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:   productID,
        UserID:      userID,
        Name:        "Described",
        Description: "Freshly brewed coffee beans",
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, "Freshly brewed coffee beans", product.Description)
}

func TestUpdateProductExtendedFields(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ExtendedUpdate"}))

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
}

func TestUpdateProductPriceExceedsMax(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceCap"}))

    err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     10_000_001,
    })

    require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
}

func TestApproveOwnProduct(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    ownUserID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: ownUserID, Name: "OwnApprove"}))

    err := service.ApproveProduct(ctx, contract.ApproveProduct{
        ProductID:   productID,
        ModeratorID: ownUserID,
    })

    require.ErrorIs(t, err, contract.ErrSelfModeration)
}

func TestRejectProductShortReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ShortReject"}))

    err := service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      "Short",
    })

    require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
}

func TestGetProductWithTimestamps(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Timestamps"}))

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID, IncludeTimestamps: true})

    require.NoError(t, err)
    require.NotEmpty(t, product.CreatedAt)
    require.NotEmpty(t, product.UpdatedAt)
}

func TestPendingProductsPagination(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    cleanupProduct(t, ctx, pid1)
    cleanupProduct(t, ctx, pid2)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"}))

    products, err := service.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})

    require.NoError(t, err)
    require.Len(t, products, 1)
}

func TestListProductsFilterByCreatedDate(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateFilter"}))

    products, err := service.ListProducts(ctx, contract.ListProducts{
        CreatedFrom: "2099-01-01",
        CreatedTo:   "2099-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, products)
}

func TestSearchProductsInDescription(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    pid := uuid.NewString()
    otherPid := uuid.NewString()
    cleanupProduct(t, ctx, pid)
    cleanupProduct(t, ctx, otherPid)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "A striped zebra pattern"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"}))

    products, err := service.SearchProducts(ctx, contract.SearchProducts{
        Query:    "zebra",
        SearchIn: "description",
    })

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid, products[0].ID)
}

func TestSearchProductsCaseInsensitive(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    cleanupProduct(t, ctx, pid1)
    cleanupProduct(t, ctx, pid2)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "AlphaBetaProduct"}))
    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "OtherProduct"}))

    products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "alphabetaproduct"})

    require.NoError(t, err)
    require.Len(t, products, 1)
    require.Equal(t, pid1, products[0].ID)
}

func TestProductHistoryFilterByEventType(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "EventFilter"}))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID}))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        EventType: contract.EventProductCreated,
    })

    require.NoError(t, err)
    require.Len(t, history, 1)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestBlockProductWithReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockWithReason"}))
    require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Violates policy"}))

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusBlocked, product.Status)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductBlocked, history[1].Event)
    require.Equal(t, "Violates policy", history[1].Reason)
}

func TestBlockDeletedProduct(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockDeleted"}))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID}))

    err := service.BlockProduct(ctx, contract.BlockProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
    })

    require.Error(t, err)
}

func TestDeleteProductWithReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteReason"}))
    require.NoError(t, service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID, Reason: "No longer needed"}))

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusDeleted, product.Status)

    history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductDeleted, history[1].Event)
    require.Equal(t, "No longer needed", history[1].Reason)
}

func TestDeleteBlockedProduct(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteBlocked"}))
    require.NoError(t, service.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID}))

    err := service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})

    require.ErrorIs(t, err, contract.ErrProductBlocked)
}

func TestModerationStatisticsByModerator(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID}))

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

func TestProductHistoryDateRange(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateRange"}))

    history, err := service.ProductHistory(ctx, contract.ProductHistory{
        ProductID: productID,
        DateFrom:  "2020-01-01",
        DateTo:    "2020-12-31",
    })

    require.NoError(t, err)
    require.Empty(t, history)
}

func TestCreateProductIdempotency(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    key := "my-test-key-" + uuid.NewString()

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: key,
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID:      productID,
        UserID:         userID,
        Name:           "Idempotent",
        IdempotencyKey: key,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, "Idempotent", product.Name)
}

func TestCreateCatHighPriceNotAutoApproved(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    userID := uuid.NewString()

    pid := uuid.NewString()
    cleanupProduct(t, ctx, pid)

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
}

func TestSecondRejectShortReason(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShort"}))
    require.NoError(t, service.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"}))
    require.NoError(t, service.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShortFixed"}))

    err := service.RejectProduct(ctx, contract.RejectProduct{
        ProductID:   productID,
        ModeratorID: moderatorID,
        Reason:      "Второе отклонение коротко",
    })

    require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
}

func TestPriceIncreaseOver30PercentReturnsToModeration(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceJumpUp", Price: 1000}))
    require.NoError(t, service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID}))

    err := service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
        ProductID: productID,
        UserID:    userID,
        Price:     1310,
    })
    require.NoError(t, err)

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusPending, product.Status)
    require.Empty(t, product.ApproveReason)
}

func TestAutoRejectFraudulentDescription(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    require.NoError(t, service.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "FreeKeyword", Description: "Получите подарок бесплатно"}))

    product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.ProductStatusRejected, product.Status)
    require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)

    err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})

    require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
}

func TestUpdateProductAlreadyChanged(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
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

func TestGetProductNotFound(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)

    _, err := service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

    require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestCreateProductAlreadyExists(t *testing.T) {
    ctx := context.Background()
    service := newTestService(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    cleanupProduct(t, ctx, productID)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
    })
    require.NoError(t, err)

    err = service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      "Coffee",
    })

    require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func newTestService(t *testing.T, ctx context.Context) contract.Application {
    t.Helper()

    service, err := products.NewService(ctx, app.DatabaseURL)
    require.NoError(t, err)

    t.Cleanup(func() {
        service.Close()
    })

    return service
}

func cleanupProduct(t *testing.T, ctx context.Context, productID string) {
    t.Helper()

    t.Cleanup(func() {
        conn, err := pgx.Connect(ctx, app.DatabaseURL)
        require.NoError(t, err)
        defer func() {
            require.NoError(t, conn.Close(ctx))
        }()

        _, err = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        require.NoError(t, err)

        _, err = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
        require.NoError(t, err)
    })
}
