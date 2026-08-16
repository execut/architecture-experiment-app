package products_test

import (
    "context"
    "os"
    "testing"

    "architecture-bricks/app"
    "architecture-bricks/app/products"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func testDatabaseURL(t *testing.T) string {
    t.Helper()

    if value := os.Getenv("TEST_DATABASE_URL"); value != "" {
        return value
    }

    return "postgres://postgres@localhost:15433/products?sslmode=disable"
}

func newTestService(t *testing.T, ctx context.Context) *products.Service {
    t.Helper()

    service, err := products.NewService(ctx, testDatabaseURL(t))
    require.NoError(t, err)

    return service
}

func TestProductLifecycle(t *testing.T) {
    ctx := context.Background()

    service := newTestService(t, ctx)

    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()

    t.Cleanup(func() {
        _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
    })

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

    t.Run("get_not_found", func(t *testing.T) {
        _, err := service.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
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

    t.Run("update_name_not_changed", func(t *testing.T) {
        err := service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Tea",
        })

        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("approve", func(t *testing.T) {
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
        for i := range history {
            require.NotEmpty(t, history[i].ID)
            history[i].ID = ""
        }
        require.Equal(t, []contract.ProductHistoryRow{
            {
                Event: contract.EventProductCreated,
                Name:  "Coffee",
            },
            {
                Event: contract.EventProductUpdated,
                Name:  "Tea",
            },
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

        _, err = service.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})
        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("approve_already_approved", func(t *testing.T) {
        approvedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: approvedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: approvedProductID,
            UserID:    userID,
            Name:      "Approved",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   approvedProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   approvedProductID,
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)

        historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
        require.NoError(t, err)
        require.Equal(t, historyBefore, historyAfter)
    })

    t.Run("reject_already_rejected", func(t *testing.T) {
        rejectedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: rejectedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: rejectedProductID,
            UserID:    userID,
            Name:      "Rejected",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   rejectedProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        historyBefore, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   rejectedProductID,
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)

        historyAfter, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
        require.NoError(t, err)
        require.Equal(t, historyBefore, historyAfter)
    })

    t.Run("update_approved_returns_to_pending", func(t *testing.T) {
        approvedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: approvedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: approvedProductID,
            UserID:    userID,
            Name:      "Old approved",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   approvedProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: approvedProductID,
            UserID:    userID,
            Name:      "New approved",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: approvedProductID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("update_rejected_returns_to_pending", func(t *testing.T) {
        rejectedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: rejectedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: rejectedProductID,
            UserID:    userID,
            Name:      "Old rejected",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   rejectedProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: rejectedProductID,
            UserID:    userID,
            Name:      "New rejected",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: rejectedProductID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.RejectionReason)
    })

    t.Run("pending_products", func(t *testing.T) {
        pendingProductID := uuid.NewString()
        approvedProductID := uuid.NewString()
        rejectedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pendingProductID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: approvedProductID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: rejectedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pendingProductID,
            UserID:    userID,
            Name:      "Pending",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: approvedProductID,
            UserID:    userID,
            Name:      "Approved list",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: rejectedProductID,
            UserID:    userID,
            Name:      "Rejected list",
        })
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
    })

    t.Run("normalize_name", func(t *testing.T) {
        spacedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: spacedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: spacedProductID,
            UserID:    userID,
            Name:      "  Coffee  ",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: spacedProductID,
            UserID:    userID,
            Name:      "  Green   Tea  ",
        })
        require.NoError(t, err)

        product, err = service.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name)
    })

    t.Run("delete", func(t *testing.T) {
        deleteProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: deleteProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: deleteProductID,
            UserID:    userID,
            Name:      "ToDelete",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: deleteProductID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: deleteProductID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("delete_already_deleted", func(t *testing.T) {
        deletedProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: deletedProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: deletedProductID,
            UserID:    userID,
            Name:      "DoubleDelete",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: deletedProductID,
            UserID:    userID,
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: deletedProductID,
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })

    t.Run("restore", func(t *testing.T) {
        restoreProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: restoreProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: restoreProductID,
            UserID:    userID,
            Name:      "ToRestore",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: restoreProductID,
            UserID:    userID,
        })
        require.NoError(t, err)

        err = service.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: restoreProductID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: restoreProductID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("rejected_products", func(t *testing.T) {
        rejectedListID := uuid.NewString()
        approvedListID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: rejectedListID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: approvedListID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: rejectedListID,
            UserID:    userID,
            Name:      "RejectedList",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: approvedListID,
            UserID:    userID,
            Name:      "ApprovedList",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedListID, ModeratorID: moderatorID})
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedListID, ModeratorID: moderatorID})
        require.NoError(t, err)

        products, err := service.RejectedProducts(ctx, contract.RejectedProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: rejectedListID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
        require.NotContains(t, products, contract.Product{ID: approvedListID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    })

    t.Run("list_products_filter_by_status", func(t *testing.T) {
        pendingFilterID := uuid.NewString()
        approvedFilterID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pendingFilterID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: approvedFilterID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pendingFilterID,
            UserID:    userID,
            Name:      "PendingFilter",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: approvedFilterID,
            UserID:    userID,
            Name:      "ApprovedFilter",
        })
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
    })

    t.Run("approve_with_custom_reason", func(t *testing.T) {
        customApproveID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: customApproveID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: customApproveID,
            UserID:    userID,
            Name:      "CustomApprove",
        })
        require.NoError(t, err)

        customReason := "All looks good"

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   customApproveID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: customApproveID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
    })

    t.Run("reject_with_custom_reason", func(t *testing.T) {
        customRejectID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: customRejectID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: customRejectID,
            UserID:    userID,
            Name:      "CustomReject",
        })
        require.NoError(t, err)

        customReason := "Wrong category"

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   customRejectID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: customRejectID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
    })

    t.Run("create_with_category", func(t *testing.T) {
        categoryProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: categoryProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: categoryProductID,
            UserID:    userID,
            Name:      "Categorized",
            Category:  "Drinks",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: categoryProductID})
        require.NoError(t, err)
        require.Equal(t, "Drinks", product.Category)
    })

    t.Run("create_with_price", func(t *testing.T) {
        priceProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: priceProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: priceProductID,
            UserID:    userID,
            Name:      "Priced",
            Price:     uint64(1500),
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: priceProductID})
        require.NoError(t, err)
        require.Equal(t, uint64(1500), product.Price)
    })

    t.Run("create_with_quantity", func(t *testing.T) {
        quantityProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: quantityProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: quantityProductID,
            UserID:    userID,
            Name:      "Stocked",
            Quantity:  uint64(100),
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: quantityProductID})
        require.NoError(t, err)
        require.Equal(t, uint64(100), product.Quantity)
    })

    t.Run("update_price", func(t *testing.T) {
        priceUpdateID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: priceUpdateID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: priceUpdateID,
            UserID:    userID,
            Name:      "PriceUpdate",
        })
        require.NoError(t, err)

        newPrice := uint64(2500)

        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: priceUpdateID,
            UserID:    userID,
            Price:     newPrice,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: priceUpdateID})
        require.NoError(t, err)
        require.Equal(t, newPrice, product.Price)
    })

    t.Run("update_quantity", func(t *testing.T) {
        quantityUpdateID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: quantityUpdateID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: quantityUpdateID,
            UserID:    userID,
            Name:      "QuantityUpdate",
        })
        require.NoError(t, err)

        newQuantity := uint64(50)

        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: quantityUpdateID,
            UserID:    userID,
            Quantity:  newQuantity,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: quantityUpdateID})
        require.NoError(t, err)
        require.Equal(t, newQuantity, product.Quantity)
    })

    t.Run("low_stock_event", func(t *testing.T) {
        lowStockID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: lowStockID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:         lowStockID,
            UserID:            userID,
            Name:              "LowStock",
            Quantity:          uint64(100),
            LowStockThreshold: uint64(10),
        })
        require.NoError(t, err)

        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: lowStockID,
            UserID:    userID,
            Quantity:  5,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: lowStockID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 5,
        })
    })

    t.Run("price_change_history", func(t *testing.T) {
        priceHistoryID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: priceHistoryID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: priceHistoryID,
            UserID:    userID,
            Name:      "PriceHistory",
        })
        require.NoError(t, err)

        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: priceHistoryID,
            UserID:    userID,
            Price:     2000,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: priceHistoryID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event: contract.EventProductPriceChanged,
            Price: 2000,
        })
    })

    t.Run("quantity_change_history", func(t *testing.T) {
        quantityHistoryID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: quantityHistoryID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: quantityHistoryID,
            UserID:    userID,
            Name:      "QuantityHistory",
        })
        require.NoError(t, err)

        err = service.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: quantityHistoryID,
            UserID:    userID,
            Quantity:  75,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: quantityHistoryID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 75,
        })
    })

    t.Run("full_product_history", func(t *testing.T) {
        fullHistoryID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: fullHistoryID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: fullHistoryID,
            UserID:    userID,
            Name:      "FullHistory",
        })
        require.NoError(t, err)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: fullHistoryID,
            UserID:    userID,
            Name:      "FullHistoryUpdated",
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: fullHistoryID})
        require.NoError(t, err)
        require.GreaterOrEqual(t, len(history), 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, contract.EventProductUpdated, history[1].Event)
    })

    t.Run("block", func(t *testing.T) {
        blockProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: blockProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: blockProductID,
            UserID:    userID,
            Name:      "ToBlock",
        })
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   blockProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: blockProductID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("unblock", func(t *testing.T) {
        unblockProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: unblockProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: unblockProductID,
            UserID:    userID,
            Name:      "ToUnblock",
        })
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   unblockProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   unblockProductID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: unblockProductID})
        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("search_by_name", func(t *testing.T) {
        searchProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: searchProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: searchProductID,
            UserID:    userID,
            Name:      "UniqueSearchName",
        })
        require.NoError(t, err)

        products, err := service.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: searchProductID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("list_filter_by_category", func(t *testing.T) {
        catFilterID := uuid.NewString()
        otherCatID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: catFilterID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: otherCatID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: catFilterID,
            UserID:    userID,
            Name:      "CategoryFilter",
            Category:  "Drinks",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: otherCatID,
            UserID:    userID,
            Name:      "OtherCategory",
            Category:  "Food",
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
        require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
    })

    t.Run("list_filter_by_price_range", func(t *testing.T) {
        cheapID := uuid.NewString()
        expensiveID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: cheapID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: expensiveID, UserID: userID})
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

    t.Run("list_sort_by_price", func(t *testing.T) {
        lowPriceID := uuid.NewString()
        highPriceID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: lowPriceID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: highPriceID, UserID: userID})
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

        productsAsc, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
        require.NoError(t, err)
        require.Contains(t, productsAsc, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
        require.Contains(t, productsAsc, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
    })

    t.Run("list_sort_by_created_at", func(t *testing.T) {
        oldProductID := uuid.NewString()
        newProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: oldProductID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: newProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: oldProductID,
            UserID:    userID,
            Name:      "OldProduct",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: newProductID,
            UserID:    userID,
            Name:      "NewProduct",
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: oldProductID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
        require.Contains(t, products, contract.Product{ID: newProductID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
    })

    t.Run("moderation_statistics", func(t *testing.T) {
        statsApprovedID := uuid.NewString()
        statsRejectedID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: statsApprovedID, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: statsRejectedID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: statsApprovedID,
            UserID:    userID,
            Name:      "StatsApproved",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: statsRejectedID,
            UserID:    userID,
            Name:      "StatsRejected",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   statsApprovedID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   statsRejectedID,
            ModeratorID: moderatorID,
        })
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
    })

    t.Run("require_price_quantity", func(t *testing.T) {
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

    t.Run("product_name_too_long", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Name:      "A" + string(make([]byte, 200)),
        })

        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })

    t.Run("create_with_description", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })
        desc := "Freshly brewed coffee beans"

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   pid,
            UserID:      userID,
            Name:        "Described",
            Description: desc,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, desc, product.Description)
    })

    t.Run("extended_update", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "ExtendedUpdate",
        })
        require.NoError(t, err)

        newCategory := "Food"
        newPrice := uint64(2500)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID:   pid,
            UserID:      userID,
            Name:        "Updated",
            NewCategory: &newCategory,
            NewPrice:    &newPrice,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, "Updated", product.Name)
        require.Equal(t, "Food", product.Category)
        require.Equal(t, uint64(2500), product.Price)
    })

    t.Run("price_exceeds_max", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "PriceCap",
        })
        require.NoError(t, err)

        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: pid,
            UserID:    userID,
            Price:     10_000_001,
        })
        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("approve_own_product", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })
        ownUserID := uuid.NewString()

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    ownUserID,
            Name:      "OwnApprove",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   pid,
            ModeratorID: ownUserID,
        })
        require.ErrorIs(t, err, contract.ErrSelfModeration)
    })

    t.Run("reject_reason_too_short", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "ShortReject",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
            Reason:      "Short",
        })
        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
    })

    t.Run("get_with_timestamps", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "Timestamps",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{
            ProductID:         pid,
            IncludeTimestamps: true,
        })
        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })

    t.Run("pending_pagination", func(t *testing.T) {
        pid1 := uuid.NewString()
        pid2 := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid1, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid2, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid1,
            UserID:    userID,
            Name:      "Pagination1",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid2,
            UserID:    userID,
            Name:      "Pagination2",
        })
        require.NoError(t, err)

        products, err := service.PendingProducts(ctx, contract.PendingProducts{
            Page:  1,
            Limit: 1,
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
    })

    t.Run("list_filter_by_created_date", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "DateFilter",
        })
        require.NoError(t, err)

        products, err := service.ListProducts(ctx, contract.ListProducts{
            CreatedFrom: "2099-01-01",
            CreatedTo:   "2099-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, products)
    })

    t.Run("search_in_description", func(t *testing.T) {
        pid := uuid.NewString()
        otherPid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: otherPid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   pid,
            UserID:      userID,
            Name:        "SearchDesc",
            Description: "This is a unique description",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   otherPid,
            UserID:      userID,
            Name:        "OtherProduct",
            Description: "Some other description",
        })
        require.NoError(t, err)

        products, err := service.SearchProducts(ctx, contract.SearchProducts{
            Query:    "unique",
            SearchIn: "description",
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
        require.Equal(t, pid, products[0].ID)
    })

    t.Run("search_case_insensitive", func(t *testing.T) {
        pid1 := uuid.NewString()
        pid2 := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid1, UserID: userID})
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid2, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid1,
            UserID:    userID,
            Name:      "CaseSensitive",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid2,
            UserID:    userID,
            Name:      "OtherProduct",
        })
        require.NoError(t, err)

        products, err := service.SearchProducts(ctx, contract.SearchProducts{
            Query: "casesensitive",
        })
        require.NoError(t, err)
        require.Len(t, products, 1)
        require.Contains(t, products[0].ID, pid1)
    })

    t.Run("history_filter_by_event_type", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "EventFilter",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: pid,
            UserID:    userID,
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{
            ProductID: pid,
            EventType: contract.EventProductCreated,
        })
        require.NoError(t, err)
        require.Len(t, history, 1)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
    })

    t.Run("block_with_reason", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "BlockWithReason",
        })
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
            Reason:      "Violates policy",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductBlocked, history[1].Event)
        require.Equal(t, "Violates policy", history[1].Reason)
    })

    t.Run("block_deleted_product", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "BlockDeleted",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.Error(t, err)
    })

    t.Run("delete_with_reason", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "DeleteReason",
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: pid,
            UserID:    userID,
            Reason:    "No longer needed",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductDeleted, history[1].Event)
        require.Equal(t, "No longer needed", history[1].Reason)
    })

    t.Run("delete_blocked_product", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "DeleteBlocked",
        })
        require.NoError(t, err)

        err = service.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: pid,
            UserID:    userID,
        })
        require.Error(t, err)
    })

    t.Run("stats_by_moderator", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "StatsByMod",
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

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

    t.Run("history_date_range", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "DateRange",
        })
        require.NoError(t, err)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{
            ProductID: pid,
            DateFrom:  "2020-01-01",
            DateTo:    "2020-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, history)
    })

    t.Run("idempotent_create", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      pid,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: "products-test-key",
        })
        require.NoError(t, err)

        err = service.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      pid,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: "products-test-key",
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, "Idempotent", product.Name)
    })

    t.Run("auto_approve_price_limit", func(t *testing.T) {
        highPriceID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: highPriceID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: highPriceID,
            UserID:    userID,
            Name:      "Кот",
            Price:     6000,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: highPriceID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("second_reject_reason_too_short", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "RejectAgainShort",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
            Reason:      "Первое отклонение с причиной",
        })
        require.NoError(t, err)

        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "RejectAgainShortFixed",
        })
        require.NoError(t, err)

        err = service.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
            Reason:      "Второе отклонение коротко",
        })
        require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("price_change_over_30_percent_to_moderation", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "PriceJumpUp",
            Price:     1000,
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        err = service.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: pid,
            UserID:    userID,
            Price:     1310,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("fraudulent_keyword_auto_reject", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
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

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
    })

    t.Run("fraudulent_keyword_on_update", func(t *testing.T) {
        pid := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: pid,
            UserID:    userID,
            Name:      "UpdateToFreeKeyword",
            Price:     1000,
        })
        require.NoError(t, err)

        err = service.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   pid,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        fraudulentDescription := "Обновлённое описание: бесплатно"
        err = service.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID:      pid,
            UserID:         userID,
            Name:           "UpdateToFreeKeyword",
            NewDescription: &fraudulentDescription,
        })
        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: pid})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
    })

    t.Run("create_auto_approved", func(t *testing.T) {
        autoProductID := uuid.NewString()
        t.Cleanup(func() {
            _ = service.DeleteProduct(ctx, contract.DeleteProduct{ProductID: autoProductID, UserID: userID})
        })

        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: autoProductID,
            UserID:    userID,
            Name:      "Кот",
        })

        require.NoError(t, err)

        product, err := service.GetProduct(ctx, contract.GetProduct{ProductID: autoProductID})

        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

        history, err := service.ProductHistory(ctx, contract.ProductHistory{ProductID: autoProductID})

        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
        require.Equal(t, "Кот", history[0].Name)
        require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
        require.Equal(t, "Кот", history[1].Name)
        require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
    })

    t.Run("create_duplicate", func(t *testing.T) {
        err := service.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })
}

func TestCreateProduct_InvalidProductID(t *testing.T) {
    ctx := context.Background()

    service := newTestService(t, ctx)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: "not-a-uuid",
        UserID:    uuid.NewString(),
        Name:      "Coffee",
    })

    require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestCreateProduct_InvalidUserID(t *testing.T) {
    ctx := context.Background()

    service := newTestService(t, ctx)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    "not-a-uuid",
        Name:      "Coffee",
    })

    require.ErrorIs(t, err, contract.ErrInvalidUserID)
}

func TestCreateProduct_NameRequired(t *testing.T) {
    ctx := context.Background()

    service := newTestService(t, ctx)

    err := service.CreateProduct(ctx, contract.CreateProduct{
        ProductID: uuid.NewString(),
        UserID:    uuid.NewString(),
        Name:      "",
    })

    require.ErrorIs(t, err, contract.ErrProductNameRequired)
}

func TestNewApplication(t *testing.T) {
    ctx := context.Background()

    application, err := app.NewApplication(ctx)

    require.NoError(t, err)
    require.NotNil(t, application)
}
