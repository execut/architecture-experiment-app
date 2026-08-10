package domain_test

import (
    "strings"
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    productID, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    var product *domain.Product

    t.Run("create", func(t *testing.T) {
        product, err = domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, productID.String(), product.ID().String())
        require.Equal(t, userID.String(), product.UserID().String())
        require.Equal(t, "Coffee", product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, 0, product.Version())
    })

    t.Run("load_product", func(t *testing.T) {
        loaded := domain.LoadProduct(productID, userID, "Coffee", "Drinks", "desc", 1500, 100, domain.ProductStatusPending, domain.ProductApproveReasonModerator, domain.ProductRejectionReasonModerator, 1)

        require.Equal(t, productID.String(), loaded.ID().String())
        require.Equal(t, userID.String(), loaded.UserID().String())
        require.Equal(t, "Coffee", loaded.Name())
        require.Equal(t, "Drinks", loaded.Category())
        require.Equal(t, "desc", loaded.Description())
        require.Equal(t, uint64(1500), loaded.Price())
        require.Equal(t, uint64(100), loaded.Quantity())
        require.Equal(t, domain.ProductStatusPending, loaded.Status())
        require.Equal(t, domain.ProductApproveReasonModerator, loaded.ApproveReason())
        require.Equal(t, domain.ProductRejectionReasonModerator, loaded.RejectionReason())
        require.Equal(t, 1, loaded.Version())
    })

    t.Run("rename", func(t *testing.T) {
        err := product.Rename("Tea")

        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name())
    })

    t.Run("rename_same_name", func(t *testing.T) {
        err := product.Rename("Tea")

        require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
    })

    t.Run("rename_empty_name", func(t *testing.T) {
        err := product.Rename("")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })

    t.Run("approve", func(t *testing.T) {
        err := product.Approve("moderator-1", "")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
    })

    t.Run("approve_again", func(t *testing.T) {
        err := product.Approve("moderator-1", "")

        require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
    })

    t.Run("reject", func(t *testing.T) {
        err := product.Reject("moderator-2", "", false)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
    })

    t.Run("reject_again", func(t *testing.T) {
        err := product.Reject("moderator-2", "", false)

        require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
    })

    t.Run("auto_approve", func(t *testing.T) {
        product.AutoApprove()

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
    })

    t.Run("change_price", func(t *testing.T) {
        err := product.ChangePrice(2500)

        require.NoError(t, err)
        require.Equal(t, uint64(2500), product.Price())
    })

    t.Run("change_quantity", func(t *testing.T) {
        product.ChangeQuantity(50)

        require.Equal(t, uint64(50), product.Quantity())
    })

    t.Run("change_category", func(t *testing.T) {
        product.ChangeCategory("Food")

        require.Equal(t, "Food", product.Category())
    })

    t.Run("change_description", func(t *testing.T) {
        product.ChangeDescription("desc")

        require.Equal(t, "desc", product.Description())
    })

    t.Run("block", func(t *testing.T) {
        err := product.Block("moderator-1")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusBlocked, product.Status())
    })

    t.Run("unblock", func(t *testing.T) {
        product.Unblock("moderator-1")

        require.Equal(t, domain.ProductStatusPending, product.Status())
    })

    t.Run("delete", func(t *testing.T) {
        err := product.Delete(userID.String())

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusDeleted, product.Status())
    })

    t.Run("delete_again", func(t *testing.T) {
        err := product.Delete(userID.String())

        require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
    })

    t.Run("restore", func(t *testing.T) {
        product.Restore()

        require.Equal(t, domain.ProductStatusPending, product.Status())
    })
}

func TestProductRenameResetsModeration(t *testing.T) {
    t.Parallel()

    t.Run("when_approved_product_renamed_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Old", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Approve("moderator-1", "")
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())

        err = product.Rename("New")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Empty(t, product.ApproveReason())
    })

    t.Run("when_rejected_product_renamed_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Old", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Reject("moderator-1", "", false)
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())

        err = product.Rename("New")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Empty(t, product.RejectionReason())
    })
}

func TestProductNameNormalization(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "  Coffee  ", "", "", 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name())
    })

    t.Run("when_rename_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Rename("  Green   Tea  ")

        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name())
    })
}

func TestProductApproveCustomReason(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_with_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Approve("moderator-1", "All looks good")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReason("All looks good"), product.ApproveReason())
    })

    t.Run("when_approve_without_reason_then_default_reason_used", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Approve("moderator-1", "")

        require.NoError(t, err)
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
    })
}

func TestProductRejectCustomReason(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_with_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Reject("moderator-1", "Wrong category", false)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReason("Wrong category"), product.RejectionReason())
    })

    t.Run("when_reject_without_reason_then_default_reason_used", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        err = product.Reject("moderator-1", "", false)

        require.NoError(t, err)
        require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
    })
}

func TestProductRequirePriceQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_require_price_and_price_zero_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        _, err = domain.NewProduct(productID, userID, "NoPrice", "", "", 0, 100, true, "")

        require.ErrorIs(t, err, domain.ErrProductPriceRequired)
    })

    t.Run("when_require_quantity_and_quantity_zero_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        _, err = domain.NewProduct(productID, userID, "NoQuantity", "", "", 100, 0, true, "")

        require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
    })

    t.Run("when_require_price_and_quantity_satisfied_then_success", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "OK", "", "", 100, 50, true, "")

        require.NoError(t, err)
        require.Equal(t, uint64(100), product.Price())
        require.Equal(t, uint64(50), product.Quantity())
    })
}

func TestProductNameTooLong(t *testing.T) {
    t.Parallel()

    t.Run("when_name_longer_than_200_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        longName := "A" + strings.Repeat("a", 200)

        _, err = domain.NewProduct(productID, userID, longName, "", "", 0, 0, false, "")

        require.ErrorIs(t, err, domain.ErrProductNameTooLong)
    })
}

func TestProductPriceExceeded(t *testing.T) {
    t.Parallel()

    t.Run("when_change_price_exceeds_max_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.ChangePrice(10_000_001)

        require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
    })
}

func TestProductSelfModeration(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_own_product_then_error", func(t *testing.T) {
        t.Parallel()

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(mustProductID(t), userID, "OwnApprove", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.Approve(userID.String(), "")

        require.ErrorIs(t, err, domain.ErrSelfModeration)
    })
}

func mustProductID(t *testing.T) domain.ProductID {
    t.Helper()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    return id
}

func TestProductRejectReasonTooShort(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_reason_short_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "ShortReject", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.Reject("moderator-1", "Short", false)

        require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
    })
}

func mustUserID(t *testing.T) domain.UserID {
    t.Helper()

    id, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    return id
}

func TestProductBlockDeleted(t *testing.T) {
    t.Parallel()

    t.Run("when_block_deleted_product_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "BlockDeleted", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.Delete("user-1")
        require.NoError(t, err)

        err = product.Block("moderator-1")

        require.Error(t, err)
    })
}

func TestProductDeleteBlocked(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "DeleteBlocked", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.Block("moderator-1")
        require.NoError(t, err)

        err = product.Delete("user-1")

        require.ErrorIs(t, err, domain.ErrProductBlocked)
    })
}

func TestProductSecondRejectReason(t *testing.T) {
    t.Parallel()

    t.Run("when_repeat_reject_with_short_reason_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "RejectAgain", "", "", 100, 0, false, "")
        require.NoError(t, err)

        err = product.Reject("moderator-1", "Второе отклонение коротко", true)

        require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_repeat_reject_with_long_reason_then_success", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "RejectAgain", "", "", 100, 0, false, "")
        require.NoError(t, err)

        longReason := "Это очень длинная причина повторного отклонения для детальной обратной связи"
        err = product.Reject("moderator-1", longReason, true)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
    })
}

func TestProductPriceChangeOver30Percent(t *testing.T) {
    t.Parallel()

    t.Run("when_price_increase_over_30_percent_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "PriceJump", "", "", 1000, 0, false, "")
        require.NoError(t, err)

        err = product.Approve("moderator-1", "")
        require.NoError(t, err)

        err = product.ChangePrice(1310)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Empty(t, product.ApproveReason())
    })

    t.Run("when_price_change_exactly_30_percent_then_stays_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "PriceBoundary", "", "", 1000, 0, false, "")
        require.NoError(t, err)

        err = product.Approve("moderator-1", "")
        require.NoError(t, err)

        err = product.ChangePrice(1300)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
    })
}

func TestProductAutoRejectFraudulent(t *testing.T) {
    t.Parallel()

    t.Run("when_description_has_free_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "FreeKeyword", "", "Получите подарок бесплатно", 0, 0, false, "")
        require.NoError(t, err)

        rejected := product.AutoRejectIfFraudulent()

        require.True(t, rejected)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
    })

    t.Run("when_approve_auto_rejected_product_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "NoManualApprove", "", "Товар бесплатно", 0, 0, false, "")
        require.NoError(t, err)

        product.AutoRejectIfFraudulent()

        err = product.Approve("moderator-1", "")

        require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
    })
}

func TestProductAutoApproveIfEligible(t *testing.T) {
    t.Parallel()

    t.Run("when_name_cat_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Кот", "", "", 0, 0, false, "")
        require.NoError(t, err)

        eligible := product.AutoApproveIfEligible()

        require.True(t, eligible)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
    })

    t.Run("when_name_dog_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Собака", "", "", 0, 0, false, "")
        require.NoError(t, err)

        eligible := product.AutoApproveIfEligible()

        require.True(t, eligible)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
    })

    t.Run("when_other_name_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        product, err := domain.NewProduct(productID, userID, "Coffee", "", "", 0, 0, false, "")
        require.NoError(t, err)

        eligible := product.AutoApproveIfEligible()

        require.False(t, eligible)
        require.Equal(t, domain.ProductStatusPending, product.Status())
    })

    t.Run("when_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "Кот", "", "", 6000, 0, false, "")
        require.NoError(t, err)

        eligible := product.AutoApproveIfEligible()

        require.False(t, eligible)
        require.Equal(t, domain.ProductStatusPending, product.Status())
    })

    t.Run("when_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(mustProductID(t), mustUserID(t), "Кот", "", "", 5000, 0, false, "")
        require.NoError(t, err)

        eligible := product.AutoApproveIfEligible()

        require.True(t, eligible)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
    })
}

func TestNewProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_name_empty_then_error", func(t *testing.T) {
        t.Parallel()

        productID, err := domain.NewProductID(uuid.NewString())
        require.NoError(t, err)

        userID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        _, err = domain.NewProduct(productID, userID, "", "", "", 0, 0, false, "")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}
