package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    productID := uuid.NewString()
    userID := uuid.NewString()
    var product *domain.Product

    t.Run("when_create_then_product_created", func(t *testing.T) {
        created, err := domain.NewProduct(productID, userID, "Coffee")
        require.NoError(t, err)

        product = created
        require.Equal(t, productID, product.ID)
        require.Equal(t, userID, product.UserID)
        require.Equal(t, "Coffee", product.Name)
        require.Equal(t, domain.ProductStatusPending, product.Status)
        require.Equal(t, 1, product.Version)
    })

    t.Run("when_update_name_then_name_changed_and_version_incremented", func(t *testing.T) {
        err := product.UpdateName("Tea")

        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name)
        require.Equal(t, 2, product.Version)
    })

    t.Run("when_approve_then_product_approved", func(t *testing.T) {
        err := product.Approve(uuid.NewString(), "Moderator")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status)
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason)
        require.Equal(t, 3, product.Version)
    })

    t.Run("when_reject_then_product_rejected", func(t *testing.T) {
        err := product.Reject("", false)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status)
        require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason)
        require.Equal(t, 4, product.Version)
    })
}

func TestProductAutoApprove(t *testing.T) {
    t.Parallel()

    userID := uuid.NewString()

    t.Run("when_cat_name_then_should_auto_approve", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Кот")
        require.NoError(t, err)

        require.True(t, product.ShouldAutoApprove())
    })

    t.Run("when_dog_name_then_should_auto_approve", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Собака")
        require.NoError(t, err)

        require.True(t, product.ShouldAutoApprove())
    })

    t.Run("when_other_name_then_not_auto_approve", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Coffee")
        require.NoError(t, err)

        require.False(t, product.ShouldAutoApprove())
    })

    t.Run("when_cat_with_price_above_max_then_not_auto_approve", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Кот")
        require.NoError(t, err)
        product.SetPrice(6000)

        require.False(t, product.ShouldAutoApprove())
    })

    t.Run("when_cat_with_price_at_max_then_auto_approve", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Кот")
        require.NoError(t, err)
        product.SetPrice(5000)

        require.True(t, product.ShouldAutoApprove())
    })

    t.Run("when_auto_approve_then_approved_with_auto_reason", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Собака")
        require.NoError(t, err)

        err = product.AutoApprove()

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status)
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductApproveCustomReason(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_with_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Approve(uuid.NewString(), "All looks good")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status)
        require.Equal(t, domain.ProductApproveReason("All looks good"), product.ApproveReason)
    })
}

func TestProductMaybeReturnToModeration(t *testing.T) {
    t.Parallel()

    t.Run("when_price_increase_over_30_percent_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)
        product.SetPrice(1000)
        err = product.Approve(uuid.NewString(), "Moderator")
        require.NoError(t, err)

        product.SetPrice(1310)
        product.MaybeReturnToModeration(1000)

        require.Equal(t, domain.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
    })

    t.Run("when_price_change_exactly_30_percent_then_stays_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)
        product.SetPrice(1000)
        err = product.Approve(uuid.NewString(), "Moderator")
        require.NoError(t, err)

        product.SetPrice(1300)
        product.MaybeReturnToModeration(1000)

        require.Equal(t, domain.ProductStatusApproved, product.Status)
    })

    t.Run("when_price_decrease_over_30_percent_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)
        product.SetPrice(1000)
        err = product.Approve(uuid.NewString(), "Moderator")
        require.NoError(t, err)

        product.SetPrice(690)
        product.MaybeReturnToModeration(1000)

        require.Equal(t, domain.ProductStatusPending, product.Status)
    })
}

func TestProductAutoReject(t *testing.T) {
    t.Parallel()

    t.Run("when_free_keyword_then_should_auto_reject", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)
        product.SetDescription("Получите подарок бесплатно при покупке")

        require.True(t, product.ShouldAutoReject())
    })

    t.Run("when_guarantee_keyword_then_should_auto_reject", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)
        product.SetDescription("Гарантия 100% на все товары")

        require.True(t, product.ShouldAutoReject())
    })

    t.Run("when_auto_reject_then_status_rejected_with_auto_reason", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.AutoReject()

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status)
        require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason)
    })

    t.Run("when_approve_auto_rejected_then_cannot_be_approved_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.AutoReject()
        require.NoError(t, err)

        err = product.Approve(uuid.NewString(), "Moderator")

        require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
    })
}

func TestProductApproveOwnProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_own_then_self_moderation_error", func(t *testing.T) {
        t.Parallel()

        ownerID := uuid.NewString()
        product, err := domain.NewProduct(uuid.NewString(), ownerID, "OwnApprove")
        require.NoError(t, err)

        err = product.Approve(ownerID, "Moderator")

        require.ErrorIs(t, err, domain.ErrSelfModeration)
        require.Equal(t, 1, product.Version)
    })
}

func TestProductApproveAlreadyApproved(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_approved_then_already_approved_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Approve(uuid.NewString(), "Moderator")
        require.NoError(t, err)

        err = product.Approve(uuid.NewString(), "Moderator")

        require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductNameNormalization(t *testing.T) {
    t.Parallel()

    userID := uuid.NewString()

    t.Run("when_create_with_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "  Coffee  ")

        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name)
    })

    t.Run("when_update_with_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "Coffee")
        require.NoError(t, err)

        err = product.UpdateName("  Green   Tea  ")

        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name)
    })

    t.Run("when_create_all_spaces_then_name_required", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), userID, "   ")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}

func TestProductDelete(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_then_status_deleted", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Delete()

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusDeleted, product.Status)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductDeleteAlreadyDeleted(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_deleted_then_already_deleted_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Delete()
        require.NoError(t, err)

        err = product.Delete()

        require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductRestore(t *testing.T) {
    t.Parallel()

    t.Run("when_restore_deleted_then_not_deleted", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Delete()
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusDeleted, product.Status)

        err = product.Restore()

        require.NoError(t, err)
        require.NotEqual(t, domain.ProductStatusDeleted, product.Status)
        require.Equal(t, domain.ProductStatusPending, product.Status)
    })
}

func TestProductCategory(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_category_then_category_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "Drinks")

        require.NoError(t, err)
        require.Equal(t, "Drinks", product.Category)
    })

    t.Run("when_create_without_category_then_category_empty", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")

        require.NoError(t, err)
        require.Empty(t, product.Category)
    })
}

func TestProductPrice(t *testing.T) {
    t.Parallel()

    t.Run("when_set_price_then_price_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetPrice(1500)

        require.Equal(t, uint64(1500), product.Price)
    })
}

func TestProductQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_set_quantity_then_quantity_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetQuantity(100)

        require.Equal(t, uint64(100), product.Quantity)
    })
}

func TestProductDescription(t *testing.T) {
    t.Parallel()

    t.Run("when_set_description_then_description_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetDescription("Freshly brewed coffee beans")

        require.Equal(t, "Freshly brewed coffee beans", product.Description)
    })
}

func TestProductSetCategory(t *testing.T) {
    t.Parallel()

    t.Run("when_set_category_then_category_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetCategory("Food")

        require.Equal(t, "Food", product.Category)
    })
}

func TestProductLowStock(t *testing.T) {
    t.Parallel()

    t.Run("when_quantity_below_threshold_then_low_stock", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetLowStockThreshold(10)
        product.SetQuantity(5)

        require.True(t, product.IsLowStock())
    })

    t.Run("when_quantity_above_threshold_then_not_low_stock", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        product.SetLowStockThreshold(10)
        product.SetQuantity(50)

        require.False(t, product.IsLowStock())
    })
}

func TestProductBlock(t *testing.T) {
    t.Parallel()

    t.Run("when_block_then_status_blocked", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Block()

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusBlocked, product.Status)
        require.Equal(t, 2, product.Version)
    })

    t.Run("when_block_deleted_then_not_deleted_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Delete()
        require.NoError(t, err)

        err = product.Block()

        require.ErrorIs(t, err, domain.ErrProductNotDeleted)
    })
}

func TestProductUnblock(t *testing.T) {
    t.Parallel()

    t.Run("when_unblock_blocked_then_not_blocked", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Block()
        require.NoError(t, err)

        err = product.Unblock()

        require.NoError(t, err)
        require.NotEqual(t, domain.ProductStatusBlocked, product.Status)
        require.Equal(t, domain.ProductStatusPending, product.Status)
    })
}

func TestProductEnsurePriceQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_require_and_zero_price_then_price_required", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "NoPrice")
        require.NoError(t, err)
        product.SetQuantity(100)

        err = product.EnsurePriceQuantity(true)

        require.ErrorIs(t, err, domain.ErrProductPriceRequired)
    })

    t.Run("when_require_and_zero_quantity_then_quantity_required", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "NoQuantity")
        require.NoError(t, err)
        product.SetPrice(100)

        err = product.EnsurePriceQuantity(true)

        require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
    })

    t.Run("when_require_and_all_set_then_no_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Ok")
        require.NoError(t, err)
        product.SetPrice(100)
        product.SetQuantity(100)

        err = product.EnsurePriceQuantity(true)

        require.NoError(t, err)
    })
}

func TestProductValidatePriceLimit(t *testing.T) {
    t.Parallel()

    t.Run("when_price_exceeds_max_then_price_exceeded_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "PriceCap")
        require.NoError(t, err)
        product.SetPrice(10000001)

        err = product.ValidatePriceLimit()

        require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
    })

    t.Run("when_price_within_limit_then_no_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "PriceCap")
        require.NoError(t, err)
        product.SetPrice(5000)

        err = product.ValidatePriceLimit()

        require.NoError(t, err)
    })
}

func TestProductDeleteBlocked(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_blocked_then_blocked_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Block()
        require.NoError(t, err)

        err = product.Delete()

        require.ErrorIs(t, err, domain.ErrProductBlocked)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductUpdateApprovedReturnsToPending(t *testing.T) {
    t.Parallel()

    t.Run("when_update_approved_then_status_pending_and_reasons_cleared", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Old approved")
        require.NoError(t, err)

        err = product.Approve(uuid.NewString(), "Moderator")
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status)

        err = product.UpdateName("New approved")

        require.NoError(t, err)
        require.Equal(t, "New approved", product.Name)
        require.Equal(t, domain.ProductStatusPending, product.Status)
        require.Empty(t, product.ApproveReason)
        require.Empty(t, product.RejectionReason)
    })
}

func TestProductUpdateRejectedReturnsToPending(t *testing.T) {
    t.Parallel()

    t.Run("when_update_rejected_then_status_pending_and_rejection_reason_cleared", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Old rejected")
        require.NoError(t, err)

        err = product.Reject("", false)
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status)

        err = product.UpdateName("New rejected")

        require.NoError(t, err)
        require.Equal(t, "New rejected", product.Name)
        require.Equal(t, domain.ProductStatusPending, product.Status)
        require.Empty(t, product.RejectionReason)
    })
}

func TestProductRejectShortReason(t *testing.T) {
    t.Parallel()

    t.Run("when_short_reason_then_reject_reason_too_short_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "ShortReject")
        require.NoError(t, err)

        err = product.Reject("Short", false)

        require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
        require.Equal(t, 1, product.Version)
    })
}

func TestProductRejectSecondTooShort(t *testing.T) {
    t.Parallel()

    t.Run("when_repeat_with_short_reason_then_second_reason_too_short_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "RejectAgain")
        require.NoError(t, err)

        err = product.Reject("Второе отклонение коротко", true)

        require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
    })
}

func TestProductRejectCustomReason(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_with_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Reject("Wrong category", false)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status)
        require.Equal(t, domain.ProductRejectionReason("Wrong category"), product.RejectionReason)
    })
}

func TestProductRejectAlreadyRejected(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_rejected_then_already_rejected_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee")
        require.NoError(t, err)

        err = product.Reject("", false)
        require.NoError(t, err)

        err = product.Reject("", false)

        require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
        require.Equal(t, 2, product.Version)
    })
}

func TestProductNewProductErrors(t *testing.T) {
    t.Parallel()

    validID := uuid.NewString()
    validUserID := uuid.NewString()

    t.Run("when_invalid_product_id_then_invalid_product_id_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct("not-a-uuid", validUserID, "Coffee")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_invalid_user_id_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, "not-a-uuid", "Coffee")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_product_name_required_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, validUserID, "")

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })

    t.Run("when_too_long_name_then_name_too_long_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, validUserID, "A"+string(make([]byte, 200)))

        require.Nil(t, product)
        require.ErrorIs(t, err, domain.ErrProductNameTooLong)
    })
}

func TestProductUpdateNameErrors(t *testing.T) {
    t.Parallel()

    validID := uuid.NewString()
    validUserID := uuid.NewString()

    t.Run("when_same_name_then_name_not_changed_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, validUserID, "Coffee")
        require.NoError(t, err)

        err = product.UpdateName("Coffee")

        require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
    })

    t.Run("when_empty_name_then_product_name_required_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(validID, validUserID, "Coffee")
        require.NoError(t, err)

        err = product.UpdateName("")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}
