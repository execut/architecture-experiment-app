package integration_test

import (
    "context"
    "errors"
    "fmt"
    "os"
    "strconv"
    "sync"
    "testing"

    "architecture-bricks/contract"
    testhelper "architecture-bricks/integration/tests"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestApplication_BusinessTasks(t *testing.T) {
    t.Parallel()

    testApplicationBusinessTasks(t)
}

func testApplicationBusinessTasks(t *testing.T) {
    t.Helper()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    moderatorID := uuid.NewString()
    updatedName := "Tea"
    maxTaskNo := testTaskNo(t)
    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, productID)
    })

    // Задача 1: создавать товар с указанием uuid и названия.
    if maxTaskNo >= 1 {
        t.Run("when_create_product_with_uuid_and_name_then_product_created", func(t *testing.T) {
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      testhelper.TestProductName,
            })

            require.NoError(t, err)

            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: "not-a-uuid",
                UserID:    userID,
                Name:      testhelper.TestProductName,
            })
            require.ErrorIs(t, err, contract.ErrInvalidProductID)

            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: uuid.NewString(),
                UserID:    "not-a-uuid",
                Name:      testhelper.TestProductName,
            })
            require.ErrorIs(t, err, contract.ErrInvalidUserID)

            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: uuid.NewString(),
                UserID:    userID,
                Name:      "",
            })
            require.ErrorIs(t, err, contract.ErrProductNameRequired)

            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      "Another",
            })
            require.ErrorIs(t, err, contract.ErrProductAlreadyExists)

            testConcurrentCreate(t)
        })
    }

    // Задача 2: получать параметры товара по uuid.
    if maxTaskNo >= 2 {
        t.Run("when_get_product_by_uuid_then_product_parameters_returned", func(t *testing.T) {
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

            require.NoError(t, err)
            require.Equal(t, contract.Product{
                ID:     productID,
                Name:   testhelper.TestProductName,
                UserID: userID,
                Status: contract.ProductStatusPending,
            }, product)

            _, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

            require.ErrorIs(t, err, contract.ErrProductNotFound)
        })
    }

    // Задача 3: обновлять название товара и возвращать ошибку, если название не изменилось.
    if maxTaskNo >= 3 {
        t.Run("when_update_product_name_then_name_updated", func(t *testing.T) {
            err := application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      updatedName,
            })

            require.NoError(t, err)

            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

            require.NoError(t, err)
            require.Equal(t, contract.Product{
                ID:     productID,
                Name:   updatedName,
                UserID: userID,
                Status: contract.ProductStatusPending,
            }, product)

            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      updatedName,
            })
            require.ErrorIs(t, err, contract.ErrProductNameNotChanged)

            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: uuid.NewString(),
                UserID:    userID,
                Name:      "NewName",
            })
            require.ErrorIs(t, err, contract.ErrProductNotFound)

            testConcurrentUpdate(t)
        })
    }

    // Задача 4: одобрять товар с uuid модератора и причиной одобрения "Moderator".
    if maxTaskNo >= 4 {
        t.Run("when_approve_product_with_moderator_uuid_then_product_approved", func(t *testing.T) {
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
    }

    // Задача 5: отклонять товар с uuid модератора и причиной отклонения "Moderator".
    if maxTaskNo >= 5 {
        t.Run("when_reject_product_with_moderator_uuid_then_product_rejected", func(t *testing.T) {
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
    }

    // Задача 6: автоматически одобрять товары с названием Кот и Собака с причиной "Auto".
    if maxTaskNo >= 6 {
        t.Run("when_create_cat_or_dog_product_then_product_auto_approved", func(t *testing.T) {
            testApplicationProductAutoApprove(t, ctx, databaseURL, application, userID, testhelper.TestProductNameCat)
            testApplicationProductAutoApprove(t, ctx, databaseURL, application, userID, testhelper.TestProductNameDog)
        })
    }

    // Задача 7: получать историю действий с товаром.
    if maxTaskNo >= 7 {
        t.Run("when_get_product_history_then_action_history_returned", func(t *testing.T) {
            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

            require.NoError(t, err)
            require.Len(t, history, 4)
            for i := range history {
                require.NotEmpty(t, history[i].ID)
                history[i].ID = ""
            }
            require.Equal(t, []contract.ProductHistoryRow{
                {
                    Event: contract.EventProductCreated,
                    Name:  testhelper.TestProductName,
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

            _, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})
            require.ErrorIs(t, err, contract.ErrInvalidProductID)
        })
    }

    // Задача 8: не одобрять повторно уже одобренный товар.
    if maxTaskNo >= 8 {
        t.Run("when_approve_already_approved_product_then_error_returned_and_history_not_changed", func(t *testing.T) {
            approvedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, approvedProductID)
            })
            testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Approved")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   approvedProductID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)
            historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
            require.NoError(t, err)

            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   approvedProductID,
                ModeratorID: moderatorID,
            })

            require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
            historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: approvedProductID})
            require.NoError(t, err)
            require.Equal(t, historyBefore, historyAfter)
        })
    }

    // Задача 9: не отклонять повторно уже отклонённый товар.
    if maxTaskNo >= 9 {
        t.Run("when_reject_already_rejected_product_then_error_returned_and_history_not_changed", func(t *testing.T) {
            rejectedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, rejectedProductID)
            })
            testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Rejected")
            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   rejectedProductID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)
            historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
            require.NoError(t, err)

            err = application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   rejectedProductID,
                ModeratorID: moderatorID,
            })

            require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
            historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: rejectedProductID})
            require.NoError(t, err)
            require.Equal(t, historyBefore, historyAfter)
        })
    }

    // Задача 10: после изменения названия одобренный товар снова ожидает модерации.
    if maxTaskNo >= 10 {
        t.Run("when_update_approved_product_name_then_product_returns_to_pending_moderation", func(t *testing.T) {
            approvedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, approvedProductID)
            })
            testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Old approved")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   approvedProductID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: approvedProductID,
                UserID:    userID,
                Name:      "New approved",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: approvedProductID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.ApproveReason)
        })
    }

    // Задача 11: после изменения названия отклонённый товар снова ожидает модерации.
    if maxTaskNo >= 11 {
        t.Run("when_update_rejected_product_name_then_product_returns_to_pending_moderation", func(t *testing.T) {
            rejectedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, rejectedProductID)
            })
            testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Old rejected")
            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   rejectedProductID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: rejectedProductID,
                UserID:    userID,
                Name:      "New rejected",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: rejectedProductID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.RejectionReason)
        })
    }

    // Задача 12: получать список товаров, ожидающих модерации.
    if maxTaskNo >= 12 {
        t.Run("when_get_pending_products_then_only_products_waiting_for_moderation_returned", func(t *testing.T) {
            pendingProductID := uuid.NewString()
            approvedProductID := uuid.NewString()
            rejectedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{pendingProductID, approvedProductID, rejectedProductID})
            })
            testApplicationCreateProduct(t, ctx, application, pendingProductID, userID, "Pending")
            testApplicationCreateProduct(t, ctx, application, approvedProductID, userID, "Approved list")
            testApplicationCreateProduct(t, ctx, application, rejectedProductID, userID, "Rejected list")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedProductID, ModeratorID: moderatorID})
            require.NoError(t, err)
            err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedProductID, ModeratorID: moderatorID})
            require.NoError(t, err)

            products, err := application.PendingProducts(ctx, contract.PendingProducts{})

            require.NoError(t, err)
            require.Contains(t, products, contract.Product{ID: pendingProductID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
            require.NotContains(t, products, contract.Product{ID: approvedProductID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
            require.NotContains(t, products, contract.Product{ID: rejectedProductID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
        })
    }

    // Задача 13: корректно обрабатывать лишние пробелы в названии товара.
    if maxTaskNo >= 13 {
        t.Run("when_create_or_update_product_with_extra_spaces_then_name_normalized", func(t *testing.T) {
            spacedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, spacedProductID)
            })

            err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: spacedProductID, UserID: userID, Name: "  Coffee  "})

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
            require.NoError(t, err)
            require.Equal(t, "Coffee", product.Name)

            err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: spacedProductID, UserID: userID, Name: "  Green   Tea  "})

            require.NoError(t, err)
            product, err = application.GetProduct(ctx, contract.GetProduct{ProductID: spacedProductID})
            require.NoError(t, err)
            require.Equal(t, "Green Tea", product.Name)
        })
    }

    // Задача 14: удалять товар.
    if maxTaskNo >= 14 {
        t.Run("when_delete_product_then_product_deleted", func(t *testing.T) {
            deleteProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, deleteProductID)
            })
            testApplicationCreateProduct(t, ctx, application, deleteProductID, userID, "ToDelete")

            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: deleteProductID,
                UserID:    userID,
            })

            require.NoError(t, err)

            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: deleteProductID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusDeleted, product.Status)
        })
    }

    // Задача 15: ошибка при удалении уже удалённого товара.
    if maxTaskNo >= 15 {
        t.Run("when_delete_already_deleted_product_then_error", func(t *testing.T) {
            deletedProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, deletedProductID)
            })
            testApplicationCreateProduct(t, ctx, application, deletedProductID, userID, "DoubleDelete")
            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: deletedProductID,
                UserID:    userID,
            })
            require.NoError(t, err)

            err = application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: deletedProductID,
                UserID:    userID,
            })

            require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
        })
    }

    // Задача 16: восстанавливать удалённый товар.
    if maxTaskNo >= 16 {
        t.Run("when_restore_deleted_product_then_product_restored", func(t *testing.T) {
            restoreProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, restoreProductID)
            })
            testApplicationCreateProduct(t, ctx, application, restoreProductID, userID, "ToRestore")
            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: restoreProductID,
                UserID:    userID,
            })
            require.NoError(t, err)

            err = application.RestoreProduct(ctx, contract.RestoreProduct{
                ProductID: restoreProductID,
                UserID:    userID,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: restoreProductID})
            require.NoError(t, err)
            require.NotEqual(t, contract.ProductStatusDeleted, product.Status)
        })
    }

    // Задача 17: восстановленный товар снова ожидает модерации.
    if maxTaskNo >= 17 {
        t.Run("when_restore_deleted_product_then_product_status_pending", func(t *testing.T) {
            pendingAfterRestoreID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, pendingAfterRestoreID)
            })
            testApplicationCreateProduct(t, ctx, application, pendingAfterRestoreID, userID, "RestorePending")
            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: pendingAfterRestoreID,
                UserID:    userID,
            })
            require.NoError(t, err)

            err = application.RestoreProduct(ctx, contract.RestoreProduct{
                ProductID: pendingAfterRestoreID,
                UserID:    userID,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pendingAfterRestoreID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
        })
    }

    // Задача 18: получать список отклонённых товаров.
    if maxTaskNo >= 18 {
        t.Run("when_get_rejected_products_then_only_rejected_returned", func(t *testing.T) {
            rejectedListID := uuid.NewString()
            approvedListID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{rejectedListID, approvedListID})
            })
            testApplicationCreateProduct(t, ctx, application, rejectedListID, userID, "RejectedList")
            testApplicationCreateProduct(t, ctx, application, approvedListID, userID, "ApprovedList")
            err := application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedListID, ModeratorID: moderatorID})
            require.NoError(t, err)
            err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedListID, ModeratorID: moderatorID})
            require.NoError(t, err)

            products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

            require.NoError(t, err)
            require.Contains(t, products, contract.Product{ID: rejectedListID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
            require.NotContains(t, products, contract.Product{ID: approvedListID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
        })
    }

    // Задача 19: фильтровать товары по статусу модерации.
    if maxTaskNo >= 19 {
        t.Run("when_list_products_filter_by_status_then_filtered_products_returned", func(t *testing.T) {
            pendingFilterID := uuid.NewString()
            approvedFilterID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{pendingFilterID, approvedFilterID})
            })
            testApplicationCreateProduct(t, ctx, application, pendingFilterID, userID, "PendingFilter")
            testApplicationCreateProduct(t, ctx, application, approvedFilterID, userID, "ApprovedFilter")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedFilterID, ModeratorID: moderatorID})
            require.NoError(t, err)

            pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
            require.NoError(t, err)
            require.Contains(t, pendingProducts, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
            require.NotContains(t, pendingProducts, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

            approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
            require.NoError(t, err)
            require.Contains(t, approvedProducts, contract.Product{ID: approvedFilterID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
            require.NotContains(t, approvedProducts, contract.Product{ID: pendingFilterID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
        })
    }

    // Задача 20: указывать произвольную причину одобрения товара.
    if maxTaskNo >= 20 {
        t.Run("when_approve_product_with_custom_reason_then_reason_saved", func(t *testing.T) {
            customApproveID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, customApproveID)
            })
            testApplicationCreateProduct(t, ctx, application, customApproveID, userID, "CustomApprove")
            customReason := "All looks good"

            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   customApproveID,
                ModeratorID: moderatorID,
                Reason:      customReason,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: customApproveID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
            require.Equal(t, contract.ProductApproveReason(customReason), product.ApproveReason)
        })
    }

    // Задача 21: указывать произвольную причину отклонения товара.
    if maxTaskNo >= 21 {
        t.Run("when_reject_product_with_custom_reason_then_reason_saved", func(t *testing.T) {
            customRejectID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, customRejectID)
            })
            testApplicationCreateProduct(t, ctx, application, customRejectID, userID, "CustomReject")
            customReason := "Wrong category"

            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   customRejectID,
                ModeratorID: moderatorID,
                Reason:      customReason,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: customRejectID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
            require.Equal(t, contract.ProductRejectionReason(customReason), product.RejectionReason)
        })
    }

    // Задача 22: указывать категорию товара при создании.
    if maxTaskNo >= 22 {
        t.Run("when_create_product_with_category_then_category_saved", func(t *testing.T) {
            categoryProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, categoryProductID)
            })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: categoryProductID,
                UserID:    userID,
                Name:      "Categorized",
                Category:  testhelper.TestProductCategory,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: categoryProductID})
            require.NoError(t, err)
            require.Equal(t, testhelper.TestProductCategory, product.Category)
        })
    }

    // Задача 23: указывать цену товара при создании.
    if maxTaskNo >= 23 {
        t.Run("when_create_product_with_price_then_price_saved", func(t *testing.T) {
            priceProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, priceProductID)
            })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: priceProductID,
                UserID:    userID,
                Name:      "Priced",
                Price:     testhelper.TestProductPrice,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: priceProductID})
            require.NoError(t, err)
            require.Equal(t, testhelper.TestProductPrice, product.Price)
        })
    }

    // Задача 24: указывать количество товара на складе при создании.
    if maxTaskNo >= 24 {
        t.Run("when_create_product_with_quantity_then_quantity_saved", func(t *testing.T) {
            quantityProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, quantityProductID)
            })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: quantityProductID,
                UserID:    userID,
                Name:      "Stocked",
                Quantity:  testhelper.TestProductQuantity,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: quantityProductID})
            require.NoError(t, err)
            require.Equal(t, testhelper.TestProductQuantity, product.Quantity)
        })
    }

    // Задача 25: редактировать цену товара.
    if maxTaskNo >= 25 {
        t.Run("when_update_product_price_then_price_updated", func(t *testing.T) {
            priceUpdateID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, priceUpdateID)
            })
            testApplicationCreateProduct(t, ctx, application, priceUpdateID, userID, "PriceUpdate")
            newPrice := uint64(2500)

            err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: priceUpdateID,
                UserID:    userID,
                Price:     newPrice,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: priceUpdateID})
            require.NoError(t, err)
            require.Equal(t, newPrice, product.Price)
        })
    }

    // Задача 26: редактировать количество товара на складе.
    if maxTaskNo >= 26 {
        t.Run("when_update_product_quantity_then_quantity_updated", func(t *testing.T) {
            quantityUpdateID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, quantityUpdateID)
            })
            testApplicationCreateProduct(t, ctx, application, quantityUpdateID, userID, "QuantityUpdate")
            newQuantity := uint64(50)

            err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
                ProductID: quantityUpdateID,
                UserID:    userID,
                Quantity:  newQuantity,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: quantityUpdateID})
            require.NoError(t, err)
            require.Equal(t, newQuantity, product.Quantity)
        })
    }

    // Задача 27: уведомление при снижении количества ниже порогового значения.
    if maxTaskNo >= 27 {
        t.Run("when_quantity_below_threshold_then_low_stock_event_recorded", func(t *testing.T) {
            lowStockID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, lowStockID)
            })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:         lowStockID,
                UserID:            userID,
                Name:              "LowStock",
                Quantity:          testhelper.TestProductQuantity,
                LowStockThreshold: testhelper.TestLowStockThreshold,
            })
            require.NoError(t, err)

            err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
                ProductID: lowStockID,
                UserID:    userID,
                Quantity:  5,
            })

            require.NoError(t, err)
            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: lowStockID})
            require.NoError(t, err)
            require.Contains(t, history, contract.ProductHistoryRow{
                Event:    contract.EventProductQuantityChanged,
                Quantity: 5,
            })
        })
    }

    // Задача 28: просматривать историю изменений цены товара.
    if maxTaskNo >= 28 {
        t.Run("when_get_price_change_history_then_events_returned", func(t *testing.T) {
            priceHistoryID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, priceHistoryID)
            })
            testApplicationCreateProduct(t, ctx, application, priceHistoryID, userID, "PriceHistory")
            err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: priceHistoryID,
                UserID:    userID,
                Price:     2000,
            })
            require.NoError(t, err)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: priceHistoryID})

            require.NoError(t, err)
            require.Contains(t, history, contract.ProductHistoryRow{
                Event: contract.EventProductPriceChanged,
                Price: 2000,
            })
        })
    }

    // Задача 29: просматривать историю изменений количества товара.
    if maxTaskNo >= 29 {
        t.Run("when_get_quantity_change_history_then_events_returned", func(t *testing.T) {
            quantityHistoryID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, quantityHistoryID)
            })
            testApplicationCreateProduct(t, ctx, application, quantityHistoryID, userID, "QuantityHistory")
            err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
                ProductID: quantityHistoryID,
                UserID:    userID,
                Quantity:  75,
            })
            require.NoError(t, err)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: quantityHistoryID})

            require.NoError(t, err)
            require.Contains(t, history, contract.ProductHistoryRow{
                Event:    contract.EventProductQuantityChanged,
                Quantity: 75,
            })
        })
    }

    // Задача 30: получать историю действий с товаром (все изменения).
    if maxTaskNo >= 30 {
        t.Run("when_get_full_product_history_then_all_actions_returned", func(t *testing.T) {
            fullHistoryID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, fullHistoryID)
            })
            testApplicationCreateProduct(t, ctx, application, fullHistoryID, userID, "FullHistory")
            err := application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: fullHistoryID, UserID: userID, Name: "FullHistoryUpdated"})
            require.NoError(t, err)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: fullHistoryID})

            require.NoError(t, err)
            require.GreaterOrEqual(t, len(history), 2)
            require.Equal(t, contract.EventProductCreated, history[0].Event)
            require.Equal(t, contract.EventProductUpdated, history[1].Event)
        })
    }

    // Задача 31: блокировать товар.
    if maxTaskNo >= 31 {
        t.Run("when_block_product_then_product_blocked", func(t *testing.T) {
            blockProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, blockProductID)
            })
            testApplicationCreateProduct(t, ctx, application, blockProductID, userID, "ToBlock")

            err := application.BlockProduct(ctx, contract.BlockProduct{
                ProductID:   blockProductID,
                ModeratorID: moderatorID,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: blockProductID})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusBlocked, product.Status)
        })
    }

    // Задача 32: разблокировать товар.
    if maxTaskNo >= 32 {
        t.Run("when_unblock_blocked_product_then_product_unblocked", func(t *testing.T) {
            unblockProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, unblockProductID)
            })
            testApplicationCreateProduct(t, ctx, application, unblockProductID, userID, "ToUnblock")
            err := application.BlockProduct(ctx, contract.BlockProduct{
                ProductID:   unblockProductID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UnblockProduct(ctx, contract.UnblockProduct{
                ProductID:   unblockProductID,
                ModeratorID: moderatorID,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: unblockProductID})
            require.NoError(t, err)
            require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
        })
    }

    // Задача 33: искать товары по названию.
    if maxTaskNo >= 33 {
        t.Run("when_search_products_by_name_then_matching_products_returned", func(t *testing.T) {
            searchProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProduct(t, ctx, databaseURL, searchProductID)
            })
            testApplicationCreateProduct(t, ctx, application, searchProductID, userID, "UniqueSearchName")

            products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

            require.NoError(t, err)
            require.Contains(t, products, contract.Product{ID: searchProductID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
        })
    }

    // Задача 34: фильтровать товары по категории.
    if maxTaskNo >= 34 {
        t.Run("when_list_products_filter_by_category_then_filtered_products_returned", func(t *testing.T) {
            catFilterID := uuid.NewString()
            otherCatID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{catFilterID, otherCatID})
            })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: catFilterID,
                UserID:    userID,
                Name:      "CategoryFilter",
                Category:  testhelper.TestProductCategory,
            })
            require.NoError(t, err)
            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: otherCatID,
                UserID:    userID,
                Name:      "OtherCategory",
                Category:  testhelper.TestProductCategoryNew,
            })
            require.NoError(t, err)

            products, err := application.ListProducts(ctx, contract.ListProducts{Category: testhelper.TestProductCategory})

            require.NoError(t, err)
            require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: testhelper.TestProductCategory})
            require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: testhelper.TestProductCategoryNew})
        })
    }

    // Задача 35: фильтровать товары по диапазону цен.
    if maxTaskNo >= 35 {
        t.Run("when_list_products_filter_by_price_range_then_filtered_products_returned", func(t *testing.T) {
            cheapID := uuid.NewString()
            expensiveID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{cheapID, expensiveID})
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
            require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
            require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
        })
    }

    // Задача 36: сортировать товары по цене.
    if maxTaskNo >= 36 {
        t.Run("when_list_products_sort_by_price_then_sorted_products_returned", func(t *testing.T) {
            lowPriceID := uuid.NewString()
            highPriceID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{lowPriceID, highPriceID})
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
            require.Contains(t, productsAsc, contract.Product{ID: lowPriceID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
            require.Contains(t, productsAsc, contract.Product{ID: highPriceID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
        })
    }

    // Задача 37: сортировать товары по дате создания.
    if maxTaskNo >= 37 {
        t.Run("when_list_products_sort_by_created_at_then_sorted_products_returned", func(t *testing.T) {
            oldProductID := uuid.NewString()
            newProductID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{oldProductID, newProductID})
            })
            testApplicationCreateProduct(t, ctx, application, oldProductID, userID, "OldProduct")
            testApplicationCreateProduct(t, ctx, application, newProductID, userID, "NewProduct")

            products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

            require.NoError(t, err)
            require.Contains(t, products, contract.Product{ID: oldProductID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
            require.Contains(t, products, contract.Product{ID: newProductID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
        })
    }

    // Задача 38: получать статистику по модерации за период.
    if maxTaskNo >= 38 {
        t.Run("when_get_moderation_statistics_then_stats_returned", func(t *testing.T) {
            statsApprovedID := uuid.NewString()
            statsRejectedID := uuid.NewString()
            t.Cleanup(func() {
                testhelper.CleanupProducts(t, ctx, databaseURL, []string{statsApprovedID, statsRejectedID})
            })
            testApplicationCreateProduct(t, ctx, application, statsApprovedID, userID, "StatsApproved")
            testApplicationCreateProduct(t, ctx, application, statsRejectedID, userID, "StatsRejected")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   statsApprovedID,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)
            err = application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   statsRejectedID,
                ModeratorID: moderatorID,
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
        })
    }

    // Задача 39: цена и количество обязательны при RequirePriceQuantity=true.
    if maxTaskNo >= 39 {
        t.Run("when_create_product_with_require_price_and_zero_price_then_error", func(t *testing.T) {
            pid := uuid.NewString()

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:            pid,
                UserID:               userID,
                Name:                 "NoPrice",
                RequirePriceQuantity: true,
                Price:                0,
                Quantity:             100,
            })

            require.ErrorIs(t, err, contract.ErrProductPriceRequired)
        })
    }

    // Задача 40: название не длиннее 200 символов.
    if maxTaskNo >= 40 {
        t.Run("when_create_product_with_too_long_name_then_error", func(t *testing.T) {
            pid := uuid.NewString()

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "A" + string(make([]byte, 200)),
            })

            require.ErrorIs(t, err, contract.ErrProductNameTooLong)
        })
    }

    // Задача 41: описание товара при создании.
    if maxTaskNo >= 41 {
        t.Run("when_create_product_with_description_then_description_saved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            desc := "Freshly brewed coffee beans"

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "Described",
                Description: desc,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, desc, product.Description)
        })
    }

    // Задача 42: расширенное обновление товара одним вызовом.
    if maxTaskNo >= 42 {
        t.Run("when_update_product_with_extended_fields_then_fields_updated", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "ExtendedUpdate")
            newCategory := "Food"
            newPrice := uint64(2500)

            err := application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "Updated",
                NewCategory: &newCategory,
                NewPrice:    &newPrice,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, "Updated", product.Name)
            require.Equal(t, "Food", product.Category)
            require.Equal(t, uint64(2500), product.Price)
        })
    }

    // Задача 43: цена не выше 10 000 000.
    if maxTaskNo >= 43 {
        t.Run("when_update_product_price_exceeds_max_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "PriceCap")

            err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: pid,
                UserID:    userID,
                Price:     10_000_001,
            })

            require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
        })
    }

    // Задача 44: модератор не может одобрить свой товар.
    if maxTaskNo >= 44 {
        t.Run("when_approve_own_product_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            ownUserID := uuid.NewString()
            testApplicationCreateProduct(t, ctx, application, pid, ownUserID, "OwnApprove")

            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: ownUserID,
            })

            require.ErrorIs(t, err, contract.ErrSelfModeration)
        })
    }

    // Задача 45: причина отклонения обязательна и не короче 10 символов.
    if maxTaskNo >= 45 {
        t.Run("when_reject_product_with_short_reason_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "ShortReject")

            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Short",
            })

            require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
        })
    }

    // Задача 46: дата создания и изменения в Product.
    if maxTaskNo >= 46 {
        t.Run("when_get_product_with_timestamps_then_dates_returned", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "Timestamps")

            product, err := application.GetProduct(ctx, contract.GetProduct{
                ProductID:         pid,
                IncludeTimestamps: true,
            })

            require.NoError(t, err)
            require.NotEmpty(t, product.CreatedAt)
            require.NotEmpty(t, product.UpdatedAt)
        })
    }

    // Задача 47: пагинация PendingProducts.
    if maxTaskNo >= 47 {
        t.Run("when_get_pending_products_with_pagination_then_limit_applied", func(t *testing.T) {
            pid1 := uuid.NewString()
            pid2 := uuid.NewString()

            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid1) })
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid2) })
            testApplicationCreateProduct(t, ctx, application, pid1, userID, "Pagination1")
            testApplicationCreateProduct(t, ctx, application, pid2, userID, "Pagination2")

            products, err := application.PendingProducts(ctx, contract.PendingProducts{
                Page:  1,
                Limit: 1,
            })

            require.NoError(t, err)
            require.Len(t, products, 1)
        })
    }

    // Задача 48: фильтр по дате создания в ListProducts.
    if maxTaskNo >= 48 {
        t.Run("when_list_products_filter_by_created_date_then_filtered", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "DateFilter")

            products, err := application.ListProducts(ctx, contract.ListProducts{
                CreatedFrom: "2099-01-01",
                CreatedTo:   "2099-12-31",
            })

            require.NoError(t, err)
            require.Empty(t, products)
        })
    }

    // Задача 49: поиск по описанию.
    if maxTaskNo >= 49 {
        t.Run("when_search_products_in_description_then_matching_returned", func(t *testing.T) {
            pid := uuid.NewString()
            otherPid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProducts(t, ctx, databaseURL, []string{pid, otherPid}) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "SearchDesc",
                Description: "This is a unique description",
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
                Query:    "unique",
                SearchIn: "description",
            })

            require.NoError(t, err)
            require.Len(t, products, 1)
            require.Equal(t, pid, products[0].ID)
        })
    }

    // Задача 50: регистронезависимый поиск.
    if maxTaskNo >= 50 {
        t.Run("when_search_products_case_insensitive_then_matching_returned", func(t *testing.T) {
            pid1 := uuid.NewString()
            pid2 := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid1) })
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid2) })
            testApplicationCreateProduct(t, ctx, application, pid1, userID, "CaseSensitive")
            testApplicationCreateProduct(t, ctx, application, pid2, userID, "OtherProduct")

            products, err := application.SearchProducts(ctx, contract.SearchProducts{
                Query: "casesensitive",
            })

            require.NoError(t, err)
            require.Len(t, products, 1)
            require.Contains(t, products[0].ID, pid1)
        })
    }

    // Задача 51: фильтр истории по типу события.
    if maxTaskNo >= 51 {
        t.Run("when_get_product_history_filter_by_event_type_then_filtered", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "EventFilter")

            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: pid,
                UserID:    userID,
            })
            require.NoError(t, err)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{
                ProductID: pid,
                EventType: contract.EventProductCreated,
            })

            require.NoError(t, err)
            require.Len(t, history, 1)
            require.Equal(t, contract.EventProductCreated, history[0].Event)
        })
    }

    // Задача 52: блокировка с причиной.
    if maxTaskNo >= 52 {
        t.Run("when_block_product_with_reason_then_reason_saved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "BlockWithReason")

            err := application.BlockProduct(ctx, contract.BlockProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Violates policy",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusBlocked, product.Status)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
            require.NoError(t, err)
            require.Len(t, history, 2)
            require.Equal(t, contract.EventProductBlocked, history[1].Event)
            require.Equal(t, "Violates policy", history[1].Reason)
        })
    }

    // Задача 53: нельзя заблокировать уже удалённый товар.
    if maxTaskNo >= 53 {
        t.Run("when_block_already_deleted_product_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "BlockDeleted")
            err := application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
            require.NoError(t, err)

            err = application.BlockProduct(ctx, contract.BlockProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })

            require.Error(t, err)
        })
    }

    // Задача 54: удаление с причиной (причина сохраняется в событии).
    if maxTaskNo >= 54 {
        t.Run("when_delete_product_with_reason_then_reason_in_event", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "DeleteReason")

            err := application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: pid,
                UserID:    userID,
                Reason:    "No longer needed",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusDeleted, product.Status)

            history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: pid})
            require.NoError(t, err)
            require.Len(t, history, 2)
            require.Equal(t, contract.EventProductDeleted, history[1].Event)
            require.Equal(t, "No longer needed", history[1].Reason)
        })
    }

    // Задача 55: нельзя удалить заблокированный товар.
    if maxTaskNo >= 55 {
        t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "DeleteBlocked")
            err := application.BlockProduct(ctx, contract.BlockProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.DeleteProduct(ctx, contract.DeleteProduct{
                ProductID: pid,
                UserID:    userID,
            })

            require.Error(t, err)
        })
    }

    // Задача 56: статистика с разбивкой по модераторам.
    if maxTaskNo >= 56 {
        t.Run("when_get_moderation_statistics_with_moderator_breakdown_then_by_moderator_populated", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "StatsByMod")
            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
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
        })
    }

    // Задача 57: история с фильтром по дате.
    if maxTaskNo >= 57 {
        t.Run("when_get_product_history_with_date_range_then_filtered", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "DateRange")

            history, err := application.ProductHistory(ctx, contract.ProductHistory{
                ProductID: pid,
                DateFrom:  "2020-01-01",
                DateTo:    "2020-12-31",
            })

            require.NoError(t, err)
            require.Empty(t, history)
        })
    }

    // Задача 58: идемпотентность CreateProduct.
    if maxTaskNo >= 58 {
        t.Run("when_create_product_with_idempotency_key_then_no_duplicate", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:      pid,
                UserID:         userID,
                Name:           "Idempotent",
                IdempotencyKey: "key-42",
            })
            require.NoError(t, err)

            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:      pid,
                UserID:         userID,
                Name:           "Idempotent",
                IdempotencyKey: "key-42",
            })
            require.NoError(t, err)

            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, "Idempotent", product.Name)
        })
    }

    // Задача 59: автоодобрение «Кот»/«Собака» не применяется при цене > 5000.
    if maxTaskNo >= 59 {
        t.Run("when_create_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      testhelper.TestProductNameCat,
                Price:     6000,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.ApproveReason)
        })

        t.Run("when_create_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      testhelper.TestProductNameCat,
                Price:     5000,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
            require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
        })

        t.Run("when_create_dog_with_price_then_auto_approved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      testhelper.TestProductNameDog,
                Price:     100,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
            require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
        })
    }

    // Задача 60: при повторном отклонении (после исправления) непустая причина не короче 50 символов.
    if maxTaskNo >= 60 {
        t.Run("when_reject_again_with_short_reason_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "RejectAgainShort")
            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Первое отклонение с причиной",
            })
            require.NoError(t, err)
            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "RejectAgainShortFixed",
            })
            require.NoError(t, err)

            err = application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Второе отклонение коротко",
            })

            require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
        })

        t.Run("when_reject_again_with_long_reason_then_rejected", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "RejectAgainFifty")
            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Первое отклонение с причиной",
            })
            require.NoError(t, err)
            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "RejectAgainFiftyFixed",
            })
            require.NoError(t, err)
            longReason := "Причина отклонения должна содержать не менее пятидесяти символов."

            err = application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      longReason,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
            require.Equal(t, contract.ProductRejectionReason(longReason), product.RejectionReason)
        })

        t.Run("when_first_reject_with_medium_reason_then_rejected", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            testApplicationCreateProduct(t, ctx, application, pid, userID, "FirstRejectMedium")

            err := application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
                Reason:      "Причина средней длины",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
        })
    }

    // Задача 61: при изменении цены более чем на 30% (в любую сторону) товар отправляется на модерацию.
    if maxTaskNo >= 61 {
        t.Run("when_update_approved_product_price_increase_over_30_percent_then_returns_to_moderation", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "PriceJumpUp",
                Price:     1000,
            })
            require.NoError(t, err)
            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: pid,
                UserID:    userID,
                Price:     1310,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.ApproveReason)
        })

        t.Run("when_update_approved_product_price_exactly_30_percent_then_stays_approved", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "PriceBoundary",
                Price:     1000,
            })
            require.NoError(t, err)
            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: pid,
                UserID:    userID,
                Price:     1300,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusApproved, product.Status)
        })

        t.Run("when_update_approved_product_price_decrease_over_30_percent_then_returns_to_moderation", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "PriceJumpDown",
                Price:     1000,
            })
            require.NoError(t, err)
            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: pid,
                UserID:    userID,
                Price:     690,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.ApproveReason)
        })

        t.Run("when_update_rejected_product_price_over_30_percent_then_returns_to_moderation", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "PriceJumpRejected",
                Price:     1000,
            })
            require.NoError(t, err)
            err = application.RejectProduct(ctx, contract.RejectProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
                ProductID: pid,
                UserID:    userID,
                Price:     1310,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusPending, product.Status)
            require.Empty(t, product.RejectionReason)
        })
    }

    // Задача 62: товары с ключевыми словами в описании («бесплатно», «гарантия 100%») автоотклоняются без возможности ручного одобрения.
    if maxTaskNo >= 62 {
        t.Run("when_create_product_with_free_keyword_in_description_then_auto_rejected", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "FreeKeyword",
                Description: "Получите подарок бесплатно при покупке",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
            require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
        })

        t.Run("when_create_product_with_guarantee_keyword_in_description_then_auto_rejected", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "GuaranteeKeyword",
                Description: "Гарантия 100% на все товары",
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
            require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
        })

        t.Run("when_approve_auto_rejected_product_then_error", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID:   pid,
                UserID:      userID,
                Name:        "NoManualApprove",
                Description: "Товар бесплатно",
            })
            require.NoError(t, err)

            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })

            require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
        })

        t.Run("when_update_approved_product_description_with_free_keyword_then_auto_rejected", func(t *testing.T) {
            pid := uuid.NewString()
            t.Cleanup(func() { testhelper.CleanupProduct(t, ctx, databaseURL, pid) })
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: pid,
                UserID:    userID,
                Name:      "UpdateToFreeKeyword",
                Price:     1000,
            })
            require.NoError(t, err)
            err = application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   pid,
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)
            fraudulentDescription := "Обновлённое описание: бесплатно"

            err = application.UpdateProduct(ctx, contract.UpdateProduct{
                ProductID:      pid,
                UserID:         userID,
                Name:           "UpdateToFreeKeyword",
                NewDescription: &fraudulentDescription,
            })

            require.NoError(t, err)
            product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
            require.NoError(t, err)
            require.Equal(t, contract.ProductStatusRejected, product.Status)
            require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
        })
    }

    // Задача 63: нельзя создать товар, если у пользователя уже есть 4 товара, ожидающих модерации.
    if maxTaskNo >= 63 {
        t.Run("when_user_has_4_pending_products_then_fifth_create_fails", func(t *testing.T) {
            productIDList := make([]string, 0, 5)
            t.Cleanup(func() { testhelper.CleanupProducts(t, ctx, databaseURL, productIDList) })
            for i := 0; i < 4; i++ {
                pid := uuid.NewString()
                productIDList = append(productIDList, pid)
                err := application.CreateProduct(ctx, contract.CreateProduct{
                    ProductID: pid,
                    UserID:    userID,
                    Name:      fmt.Sprintf("PendingLimit%d", i),
                })
                require.NoError(t, err)
            }

            fifthID := uuid.NewString()
            productIDList = append(productIDList, fifthID)
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: fifthID,
                UserID:    userID,
                Name:      "PendingLimit4",
            })

            require.ErrorIs(t, err, contract.ErrTooManyPendingProducts)
        })

        t.Run("when_user_has_3_pending_products_then_fourth_create_succeeds", func(t *testing.T) {
            productIDList := make([]string, 0, 4)
            t.Cleanup(func() { testhelper.CleanupProducts(t, ctx, databaseURL, productIDList) })
            for i := 0; i < 3; i++ {
                pid := uuid.NewString()
                productIDList = append(productIDList, pid)
                err := application.CreateProduct(ctx, contract.CreateProduct{
                    ProductID: pid,
                    UserID:    userID,
                    Name:      fmt.Sprintf("PendingOk%d", i),
                })
                require.NoError(t, err)
            }

            fourthID := uuid.NewString()
            productIDList = append(productIDList, fourthID)
            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: fourthID,
                UserID:    userID,
                Name:      "PendingOk3",
            })

            require.NoError(t, err)
        })

        t.Run("when_user_has_4_pending_products_and_one_approved_then_create_succeeds", func(t *testing.T) {
            productIDList := make([]string, 0, 5)
            t.Cleanup(func() { testhelper.CleanupProducts(t, ctx, databaseURL, productIDList) })
            for i := 0; i < 4; i++ {
                pid := uuid.NewString()
                productIDList = append(productIDList, pid)
                err := application.CreateProduct(ctx, contract.CreateProduct{
                    ProductID: pid,
                    UserID:    userID,
                    Name:      fmt.Sprintf("PendingApproved%d", i),
                })
                require.NoError(t, err)
            }
            err := application.ApproveProduct(ctx, contract.ApproveProduct{
                ProductID:   productIDList[0],
                ModeratorID: moderatorID,
            })
            require.NoError(t, err)

            fifthID := uuid.NewString()
            productIDList = append(productIDList, fifthID)
            err = application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: fifthID,
                UserID:    userID,
                Name:      "PendingAfterApprove",
            })

            require.NoError(t, err)
        })
    }
}

func testTaskNo(t testing.TB) int {
    t.Helper()

    value := os.Getenv("TASK_NO")
    if value == "" {
        return 1000
    }

    taskNo, err := strconv.Atoi(value)
    require.NoError(t, err)
    require.GreaterOrEqual(t, taskNo, 1)

    return taskNo
}

func testApplicationCreateProduct(
    t *testing.T,
    ctx context.Context,
    application contract.Application,
    productID string,
    userID string,
    name string,
) {
    t.Helper()

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      name,
    })

    require.NoError(t, err)
}

func testApplicationProductAutoApprove(
    t *testing.T,
    ctx context.Context,
    databaseURL string,
    application contract.Application,
    userID string,
    productName string,
) {
    t.Helper()

    productID := uuid.NewString()
    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      productName,
    })

    require.NoError(t, err)

    product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

    require.NoError(t, err)
    require.Equal(t, contract.Product{
        ID:            productID,
        Name:          productName,
        UserID:        userID,
        Status:        contract.ProductStatusApproved,
        ApproveReason: contract.ProductApproveReasonAuto,
    }, product)

    history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

    require.NoError(t, err)
    require.Len(t, history, 2)
    require.Equal(t, contract.EventProductCreated, history[0].Event)
    require.Equal(t, productName, history[0].Name)
    require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
    require.Equal(t, productName, history[1].Name)
    require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
}

func testConcurrentCreate(t *testing.T) {
    t.Helper()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, productID)
    })

    const goroutines = 10
    var wg sync.WaitGroup
    var mu sync.Mutex
    successCount := 0
    alreadyExistsCount := 0
    failed := false

    for range goroutines {
        wg.Add(1)
        go func() {
            defer wg.Done()

            err := application.CreateProduct(ctx, contract.CreateProduct{
                ProductID: productID,
                UserID:    userID,
                Name:      testhelper.TestProductName,
            })

            mu.Lock()
            switch {
            case err == nil:
                successCount++
            case errors.Is(err, contract.ErrProductAlreadyExists):
                alreadyExistsCount++
            default:
                failed = true
                t.Error(err)
            }
            mu.Unlock()
        }()
    }

    wg.Wait()

    if failed {
        t.FailNow()
    }
    assert.Equal(t, 1, successCount, "ровно одна горутина должна создать продукт")
    assert.Equal(t, goroutines-1, alreadyExistsCount, "остальные горутины должны получить ErrProductAlreadyExists")
}

func testConcurrentUpdate(t *testing.T) {
    t.Helper()

    databaseURL := testhelper.TestDatabaseURL(t)
    ctx := context.Background()
    testhelper.WaitDB(t, ctx, databaseURL)

    application := testhelper.NewTestApplication(t, ctx)
    productID := uuid.NewString()
    userID := uuid.NewString()
    t.Cleanup(func() {
        testhelper.CleanupProduct(t, ctx, databaseURL, productID)
    })

    err := application.CreateProduct(ctx, contract.CreateProduct{
        ProductID: productID,
        UserID:    userID,
        Name:      testhelper.TestProductName,
    })
    require.NoError(t, err, "создание продукта должно пройти перед конкурентным обновлением")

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

            err := application.UpdateProduct(ctx, contract.UpdateProduct{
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
    assert.GreaterOrEqual(t, successCount, 1, "хотя бы одна горутина должна успешно обновить продукт")
    assert.GreaterOrEqual(t, conflictCount, 1, "хотя бы одна горутина должна получить ErrProductAlreadyChanged")
    assert.Equal(t, goroutines, successCount+conflictCount, "все горутины должны либо обновить продукт, либо получить конфликт")
}
