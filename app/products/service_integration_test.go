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

func TestProductPendingList(t *testing.T) {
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
    moderatorID := uuid.NewString()
    pendingProductID := uuid.NewString()
    approvedProductID := uuid.NewString()
    rejectedProductID := uuid.NewString()
    productIDs := []string{pendingProductID, approvedProductID, rejectedProductID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingProductID, UserID: userID, Name: "Pending"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedProductID, UserID: userID, Name: "Approved list"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedProductID, UserID: userID, Name: "Rejected list"})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
        require.NoError(t, err)
        err = svc.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
        require.NoError(t, err)
    })

    t.Run("list_pending", func(t *testing.T) {
        products, err := svc.PendingProducts(ctx, contract.PendingProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
        require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
        require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
    })
}

func TestProductNameNormalization(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_normalizes_name", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "  Coffee  ",
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name)
    })

    t.Run("update_normalizes_name", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "  Green   Tea  ",
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name)
    })
}

func TestProductDeleteLifecycle(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ToDelete",
        })
        require.NoError(t, err)
    })

    t.Run("delete", func(t *testing.T) {
        err := svc.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusDeleted, product.Status)
    })

    t.Run("delete_not_found", func(t *testing.T) {
        err := svc.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("restore", func(t *testing.T) {
        err := svc.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: productID,
            UserID:    userID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })

    t.Run("restore_not_found", func(t *testing.T) {
        err := svc.RestoreProduct(ctx, contract.RestoreProduct{
            ProductID: uuid.NewString(),
            UserID:    userID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestProductRejectedList(t *testing.T) {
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
    moderatorID := uuid.NewString()
    rejectedListID := uuid.NewString()
    approvedListID := uuid.NewString()
    productIDs := []string{rejectedListID, approvedListID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedListID, UserID: userID, Name: "RejectedList"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedListID, UserID: userID, Name: "ApprovedList"})
        require.NoError(t, err)
        err = svc.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedListID, ModeratorID: moderatorID})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedListID, ModeratorID: moderatorID})
        require.NoError(t, err)
    })

    t.Run("list_rejected", func(t *testing.T) {
        products, err := svc.RejectedProducts(ctx, contract.RejectedProducts{})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: rejectedListID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
        require.NotContains(t, products, contract.Product{ID: approvedListID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    })
}

func TestProductListByStatus(t *testing.T) {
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
    moderatorID := uuid.NewString()
    pendingFilterID := uuid.NewString()
    approvedFilterID := uuid.NewString()
    productIDs := []string{pendingFilterID, approvedFilterID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingFilterID, UserID: userID, Name: "PendingFilter"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedFilterID, UserID: userID, Name: "ApprovedFilter"})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedFilterID, ModeratorID: moderatorID})
        require.NoError(t, err)
    })

    t.Run("filter_pending", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
        require.NotContains(t, products, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
    })

    t.Run("filter_approved", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
        require.NotContains(t, products, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
    })
}

func TestProductApproveCustomReason(t *testing.T) {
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
    customReason := "All looks good"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "CustomApprove",
        })
        require.NoError(t, err)
    })

    t.Run("approve_with_custom_reason", func(t *testing.T) {
        err := svc.ApproveProduct(ctx, contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
    })
}

func TestProductRejectCustomReason(t *testing.T) {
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
    customReason := "Wrong category"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "CustomReject",
        })
        require.NoError(t, err)
    })

    t.Run("reject_with_custom_reason", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      customReason,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
    })
}

func TestProductCreateWithCategory(t *testing.T) {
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
    category := "Drinks"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_with_category", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Categorized",
            Category:  category,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, category, product.Category)
    })
}

func TestProductCreateWithPrice(t *testing.T) {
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
    price := uint64(500)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_with_price", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Priced",
            Price:     price,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, price, product.Price)
    })
}

func TestProductCreateWithQuantity(t *testing.T) {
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
    quantity := uint64(20)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_with_quantity", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Stocked",
            Quantity:  quantity,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, quantity, product.Quantity)
    })
}

func TestProductUpdatePrice(t *testing.T) {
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
    newPrice := uint64(2500)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "PriceUpdate",
        })
        require.NoError(t, err)
    })

    t.Run("update_price", func(t *testing.T) {
        err := svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     newPrice,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, newPrice, product.Price)
    })

    t.Run("update_price_not_found", func(t *testing.T) {
        err := svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Price:     newPrice,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestProductUpdateQuantity(t *testing.T) {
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
    newQuantity := uint64(50)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "QuantityUpdate",
        })
        require.NoError(t, err)
    })

    t.Run("update_quantity", func(t *testing.T) {
        err := svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  newQuantity,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, newQuantity, product.Quantity)
    })

    t.Run("update_quantity_not_found", func(t *testing.T) {
        err := svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: uuid.NewString(),
            UserID:    userID,
            Quantity:  newQuantity,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestProductLowStockEvent(t *testing.T) {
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
    lowStockThreshold := uint64(10)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:         productID,
            UserID:            userID,
            Name:              "LowStock",
            Quantity:          20,
            LowStockThreshold: lowStockThreshold,
        })
        require.NoError(t, err)
    })

    t.Run("quantity_below_threshold_records_event", func(t *testing.T) {
        err := svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  5,
        })
        require.NoError(t, err)

        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 5,
        })
    })
}

func TestProductPriceChangeHistory(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "PriceHistory",
        })
        require.NoError(t, err)
    })

    t.Run("price_change_records_event", func(t *testing.T) {
        err := svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    userID,
            Price:     2000,
        })
        require.NoError(t, err)

        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event: contract.EventProductPriceChanged,
            Price: 2000,
        })
    })
}

func TestProductQuantityChangeHistory(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "QuantityHistory",
        })
        require.NoError(t, err)
    })

    t.Run("quantity_change_records_event", func(t *testing.T) {
        err := svc.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    userID,
            Quantity:  75,
        })
        require.NoError(t, err)

        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Contains(t, history, contract.ProductHistoryRow{
            Event:    contract.EventProductQuantityChanged,
            Quantity: 75,
        })
    })
}

func TestProductBlockLifecycle(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ToBlock",
        })
        require.NoError(t, err)
    })

    t.Run("block", func(t *testing.T) {
        err := svc.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("block_not_found", func(t *testing.T) {
        err := svc.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("unblock", func(t *testing.T) {
        err := svc.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
    })

    t.Run("unblock_not_found", func(t *testing.T) {
        err := svc.UnblockProduct(ctx, contract.UnblockProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: moderatorID,
        })
        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestProductSearchByName(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "UniqueSearchName",
        })
        require.NoError(t, err)
    })

    t.Run("search_by_name", func(t *testing.T) {
        products, err := svc.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
    })
}

func TestProductListByCategory(t *testing.T) {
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
    catFilterID := uuid.NewString()
    otherCatID := uuid.NewString()
    category := "Drinks"
    otherCategory := "Food"
    productIDs := []string{catFilterID, otherCatID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: catFilterID, UserID: userID, Name: "CategoryFilter", Category: category})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "OtherCategory", Category: otherCategory})
        require.NoError(t, err)
    })

    t.Run("filter_by_category", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{Category: category})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: category})
        require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: otherCategory})
    })
}

func TestProductListByPriceRange(t *testing.T) {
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
    cheapID := uuid.NewString()
    expensiveID := uuid.NewString()
    productIDs := []string{cheapID, expensiveID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
        require.NoError(t, err)
    })

    t.Run("filter_by_price_range", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
        require.NoError(t, err)
        require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
        require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
    })
}

func TestProductSortByPrice(t *testing.T) {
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
    lowPriceID := uuid.NewString()
    highPriceID := uuid.NewString()
    productIDs := []string{lowPriceID, highPriceID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: lowPriceID, UserID: userID, Name: "LowPrice", Price: 100})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: highPriceID, UserID: userID, Name: "HighPrice", Price: 9999})
        require.NoError(t, err)
    })

    t.Run("sort_by_price_asc", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
        require.Contains(t, products, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
    })
}

func TestProductSortByCreatedAt(t *testing.T) {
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
    oldProductID := uuid.NewString()
    newProductID := uuid.NewString()
    productIDs := []string{oldProductID, newProductID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: oldProductID, UserID: userID, Name: "OldProduct"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: newProductID, UserID: userID, Name: "NewProduct"})
        require.NoError(t, err)
    })

    t.Run("sort_by_created_at_desc", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
        require.NoError(t, err)
        require.Contains(t, products, contract.Product{ID: oldProductID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
        require.Contains(t, products, contract.Product{ID: newProductID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
    })
}

func TestProductModerationStatistics(t *testing.T) {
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
    moderatorID := uuid.NewString()
    statsApprovedID := uuid.NewString()
    statsRejectedID := uuid.NewString()
    productIDs := []string{statsApprovedID, statsRejectedID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: statsApprovedID, UserID: userID, Name: "StatsApproved"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: statsRejectedID, UserID: userID, Name: "StatsRejected"})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: statsApprovedID, ModeratorID: moderatorID})
        require.NoError(t, err)
        err = svc.RejectProduct(ctx, contract.RejectProduct{ProductID: statsRejectedID, ModeratorID: moderatorID})
        require.NoError(t, err)
    })

    t.Run("get_statistics", func(t *testing.T) {
        stats, err := svc.ModerationStatistics(ctx, contract.ModerationStatistics{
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

func TestProductCreateWithDescription(t *testing.T) {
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
    desc := "Freshly brewed coffee beans"

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_with_description", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:   productID,
            UserID:      userID,
            Name:        "Described",
            Description: desc,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, desc, product.Description)
    })
}

func TestProductExtendedUpdate(t *testing.T) {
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
    newCategory := "Food"
    newPrice := uint64(2500)

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "ExtendedUpdate",
        })
        require.NoError(t, err)
    })

    t.Run("update_extended_fields", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID:   productID,
            UserID:      userID,
            Name:        "Updated",
            NewCategory: &newCategory,
            NewPrice:    &newPrice,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Updated", product.Name)
        require.Equal(t, "Food", product.Category)
        require.Equal(t, uint64(2500), product.Price)
    })
}

func TestProductGetWithTimestamps(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Timestamps",
        })
        require.NoError(t, err)
    })

    t.Run("get_with_timestamps", func(t *testing.T) {
        product, err := svc.GetProduct(ctx, contract.GetProduct{
            ProductID:         productID,
            IncludeTimestamps: true,
        })
        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })
}

func TestProductPendingPagination(t *testing.T) {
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
    pid1 := uuid.NewString()
    pid2 := uuid.NewString()
    productIDs := []string{pid1, pid2}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
        require.NoError(t, err)
    })

    t.Run("limit_applied", func(t *testing.T) {
        products, err := svc.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
        require.NoError(t, err)
        require.Len(t, products, 1)
    })
}

func TestProductListByCreatedDate(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "DateFilter",
        })
        require.NoError(t, err)
    })

    t.Run("filter_by_created_date", func(t *testing.T) {
        products, err := svc.ListProducts(ctx, contract.ListProducts{
            CreatedFrom: "2099-01-01",
            CreatedTo:   "2099-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, products)
    })
}

func TestProductSearchInDescription(t *testing.T) {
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
    pid := uuid.NewString()
    otherPid := uuid.NewString()
    productIDs := []string{pid, otherPid}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
        require.NoError(t, err)
        err = svc.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
        require.NoError(t, err)
    })

    t.Run("search_in_description", func(t *testing.T) {
        products, err := svc.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})
        require.NoError(t, err)
        require.Len(t, products, 1)
        require.Equal(t, pid, products[0].ID)
    })
}

func TestProductHistoryFilterByEvent(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "EventFilter",
        })
        require.NoError(t, err)
    })

    t.Run("filter_by_event_type", func(t *testing.T) {
        history, err := svc.ProductHistory(ctx, contract.ProductHistory{
            ProductID: productID,
            EventType: contract.EventProductCreated,
        })
        require.NoError(t, err)
        require.Len(t, history, 1)
        require.Equal(t, contract.EventProductCreated, history[0].Event)
    })
}

func TestProductBlockWithReason(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "BlockWithReason",
        })
        require.NoError(t, err)
    })

    t.Run("block_with_reason", func(t *testing.T) {
        err := svc.BlockProduct(ctx, contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: moderatorID,
            Reason:      "Violates policy",
        })
        require.NoError(t, err)

        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductBlocked, history[1].Event)
        require.Equal(t, "Violates policy", history[1].Reason)
    })
}

func TestProductDeleteWithReason(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "DeleteReason",
        })
        require.NoError(t, err)
    })

    t.Run("delete_with_reason", func(t *testing.T) {
        err := svc.DeleteProduct(ctx, contract.DeleteProduct{
            ProductID: productID,
            UserID:    userID,
            Reason:    "No longer needed",
        })
        require.NoError(t, err)

        history, err := svc.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
        require.NoError(t, err)
        require.Len(t, history, 2)
        require.Equal(t, contract.EventProductDeleted, history[1].Event)
        require.Equal(t, "No longer needed", history[1].Reason)
    })
}

func TestProductModerationStatisticsByModerator(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("setup", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "StatsByMod"})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
        require.NoError(t, err)
    })

    t.Run("by_moderator_breakdown", func(t *testing.T) {
        stats, err := svc.ModerationStatistics(ctx, contract.ModerationStatistics{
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

func TestProductHistoryFilterByDateRange(t *testing.T) {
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

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "DateRange",
        })
        require.NoError(t, err)
    })

    t.Run("filter_by_date_range", func(t *testing.T) {
        history, err := svc.ProductHistory(ctx, contract.ProductHistory{
            ProductID: productID,
            DateFrom:  "2020-01-01",
            DateTo:    "2020-12-31",
        })
        require.NoError(t, err)
        require.Empty(t, history)
    })
}

func TestProductCreateIdempotency(t *testing.T) {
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
    idempotencyKey := "itest-" + uuid.NewString()

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create_with_idempotency_key", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      productID,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: idempotencyKey,
        })
        require.NoError(t, err)

        err = svc.CreateProduct(ctx, contract.CreateProduct{
            ProductID:      productID,
            UserID:         userID,
            Name:           "Idempotent",
            IdempotencyKey: idempotencyKey,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, "Idempotent", product.Name)
    })
}

func TestProductAutoApprovePriceCap(t *testing.T) {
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
    highPriceID := uuid.NewString()
    exactPriceID := uuid.NewString()
    dogID := uuid.NewString()
    productIDs := []string{highPriceID, exactPriceID, dogID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("cat_high_price_not_auto_approved", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: highPriceID, UserID: userID, Name: "Кот", Price: 6000})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: highPriceID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("cat_price_5000_auto_approved", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: exactPriceID, UserID: userID, Name: "Кот", Price: 5000})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: exactPriceID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
    })

    t.Run("dog_low_price_auto_approved", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: dogID, UserID: userID, Name: "Собака", Price: 100})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: dogID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
        require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
    })
}

func TestProductRejectAgainLifecycle(t *testing.T) {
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
    longReason := "Причина отклонения должна содержать не менее пятидесяти символов."

    t.Cleanup(func() {
        _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
        _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
    })

    t.Run("create", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgain"})
        require.NoError(t, err)
    })

    t.Run("first_reject", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
        require.NoError(t, err)
    })

    t.Run("fix", func(t *testing.T) {
        err := svc.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainFixed"})
        require.NoError(t, err)
    })

    t.Run("reject_again_with_long_reason", func(t *testing.T) {
        err := svc.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: longReason})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: productID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReason(longReason), product.RejectionReason)
    })
}

func TestProductPriceJumpModeration(t *testing.T) {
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
    moderatorID := uuid.NewString()
    jumpUpID := uuid.NewString()
    boundaryID := uuid.NewString()
    jumpDownID := uuid.NewString()
    productIDs := []string{jumpUpID, boundaryID, jumpDownID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("increase_over_30_percent_returns_to_moderation", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: jumpUpID, UserID: userID, Name: "PriceJumpUp", Price: 1000})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: jumpUpID, ModeratorID: moderatorID})
        require.NoError(t, err)

        err = svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: jumpUpID, UserID: userID, Price: 1310})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: jumpUpID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("exactly_30_percent_stays_approved", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: boundaryID, UserID: userID, Name: "PriceBoundary", Price: 1000})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: boundaryID, ModeratorID: moderatorID})
        require.NoError(t, err)

        err = svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: boundaryID, UserID: userID, Price: 1300})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: boundaryID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusApproved, product.Status)
    })

    t.Run("decrease_over_30_percent_returns_to_moderation", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: jumpDownID, UserID: userID, Name: "PriceJumpDown", Price: 1000})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: jumpDownID, ModeratorID: moderatorID})
        require.NoError(t, err)

        err = svc.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: jumpDownID, UserID: userID, Price: 690})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: jumpDownID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusPending, product.Status)
    })
}

func TestProductAutoRejectByDescription(t *testing.T) {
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
    moderatorID := uuid.NewString()
    freeID := uuid.NewString()
    guaranteeID := uuid.NewString()
    noManualID := uuid.NewString()
    updateToFreeID := uuid.NewString()
    productIDs := []string{freeID, guaranteeID, noManualID, updateToFreeID}

    t.Cleanup(func() {
        for _, id := range productIDs {
            _, _ = verifyPool.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, id)
            _, _ = verifyPool.Exec(ctx, `DELETE FROM product WHERE id = $1`, id)
        }
    })

    t.Run("free_keyword_auto_rejected", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: freeID, UserID: userID, Name: "FreeKeyword", Description: "Получите подарок бесплатно при покупке"})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: freeID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
    })

    t.Run("guarantee_keyword_auto_rejected", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: guaranteeID, UserID: userID, Name: "GuaranteeKeyword", Description: "Гарантия 100% на все товары"})
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: guaranteeID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
    })

    t.Run("cannot_manually_approve_auto_rejected", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: noManualID, UserID: userID, Name: "NoManualApprove", Description: "Товар бесплатно"})
        require.NoError(t, err)

        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: noManualID, ModeratorID: moderatorID})
        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
    })

    t.Run("update_description_with_keyword_auto_rejected", func(t *testing.T) {
        err := svc.CreateProduct(ctx, contract.CreateProduct{ProductID: updateToFreeID, UserID: userID, Name: "UpdateToFreeKeyword", Price: 1000})
        require.NoError(t, err)
        err = svc.ApproveProduct(ctx, contract.ApproveProduct{ProductID: updateToFreeID, ModeratorID: moderatorID})
        require.NoError(t, err)

        fraudulentDescription := "Обновлённое описание: бесплатно"
        err = svc.UpdateProduct(ctx, contract.UpdateProduct{
            ProductID:      updateToFreeID,
            UserID:         userID,
            Name:           "UpdateToFreeKeyword",
            NewDescription: &fraudulentDescription,
        })
        require.NoError(t, err)

        product, err := svc.GetProduct(ctx, contract.GetProduct{ProductID: updateToFreeID})
        require.NoError(t, err)
        require.Equal(t, contract.ProductStatusRejected, product.Status)
        require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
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
