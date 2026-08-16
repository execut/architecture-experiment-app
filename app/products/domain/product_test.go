package domain_test

import (
    "strings"
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

// TestProductLifecycle — live-тест жизненного цикла агрегата Product.
func TestProductLifecycle(t *testing.T) {
    id := uuid.NewString()
    userID := uuid.NewString()

    product, err := domain.NewProduct(id)
    require.NoError(t, err)

    t.Run("create", func(t *testing.T) {
        err := product.Create(userID, "Coffee", "", "", 0, 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, id, product.ID())
        require.Equal(t, userID, product.UserID())
        require.Equal(t, "Coffee", product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, int64(1), product.Version())
    })

    t.Run("update_name", func(t *testing.T) {
        err := product.UpdateName("Tea")

        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name())
        require.Equal(t, int64(2), product.Version())
    })

    t.Run("approve", func(t *testing.T) {
        err := product.Approve(uuid.NewString(), "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
        require.Equal(t, int64(3), product.Version())
    })

    t.Run("reject", func(t *testing.T) {
        err := product.Reject(uuid.NewString(), "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
        require.Equal(t, int64(4), product.Version())
    })

    t.Run("delete", func(t *testing.T) {
        err := product.Delete(uuid.NewString(), "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusDeleted, product.Status())
        require.Equal(t, int64(5), product.Version())
    })

    t.Run("restore", func(t *testing.T) {
        product.Restore(uuid.NewString())

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, int64(6), product.Version())
    })
}

func TestNewProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_id_then_error", func(t *testing.T) {
        t.Parallel()

        _, err := domain.NewProduct("not-a-uuid")

        require.ErrorIs(t, err, domain.ErrInvalidProductID)
    })

    t.Run("when_valid_id_then_success", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())

        require.NoError(t, err)
        require.NotNil(t, product)
    })
}

func TestProductCreate(t *testing.T) {
    t.Parallel()

    id := uuid.NewString()

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(id)
        require.NoError(t, err)

        err = product.Create("not-a-uuid", "Coffee", "", "", 0, 0, 0, false, "")

        require.ErrorIs(t, err, domain.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(id)
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "", "", "", 0, 0, 0, false, "")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}

func TestProductUpdatePrice(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 100, 0, 0, false, "")
    require.NoError(t, err)

    err = product.UpdatePrice(2500)
    require.NoError(t, err)

    require.Equal(t, uint64(2500), product.Price())
    require.Len(t, product.EventList(), 2)
}

func TestProductUpdatePriceExceeded(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 100, 0, 0, false, "")
    require.NoError(t, err)

    err = product.UpdatePrice(10_000_001)

    require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
    require.Equal(t, uint64(100), product.Price())
    require.Len(t, product.EventList(), 1)
}

func TestProductPriceJumpReturnsToModeration(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 1000, 0, 0, false, "")
    require.NoError(t, err)
    err = product.Approve(uuid.NewString(), "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())

    err = product.UpdatePrice(1310)
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusPending, product.Status(), "изменение >30% отправляет на модерацию")
    require.Empty(t, product.ApproveReason())
}

func TestProductPriceExact30PercentStaysApproved(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 1000, 0, 0, false, "")
    require.NoError(t, err)
    err = product.Approve(uuid.NewString(), "")
    require.NoError(t, err)

    err = product.UpdatePrice(1300)
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusApproved, product.Status(), "изменение ровно на 30% не отправляет на модерацию")
}

func TestProductUpdateQuantity(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 10, 0, false, "")
    require.NoError(t, err)

    product.UpdateQuantity(50)

    require.Equal(t, uint64(50), product.Quantity())
    require.Len(t, product.EventList(), 2)
}

func TestProductUpdateExtended(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Old", "", "Old desc", 100, 10, 0, false, "")
    require.NoError(t, err)

    newCategory := "Food"
    newPrice := uint64(2500)
    newQuantity := uint64(50)
    newDescription := "New desc"

    err = product.UpdateName("Updated")
    require.NoError(t, err)
    product.UpdateCategory(newCategory)
    product.UpdateDescription(newDescription)
    product.UpdatePrice(newPrice)
    product.UpdateQuantity(newQuantity)

    require.Equal(t, "Updated", product.Name())
    require.Equal(t, "Food", product.Category())
    require.Equal(t, "New desc", product.Description())
    require.Equal(t, uint64(2500), product.Price())
    require.Equal(t, uint64(50), product.Quantity())
    require.Len(t, product.EventList(), 6)
}

func TestProductUpdateName(t *testing.T) {
    t.Parallel()

    t.Run("when_name_not_changed_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
        require.NoError(t, err)

        err = product.UpdateName("Coffee")

        require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
        require.Equal(t, "Coffee", product.Name())
    })

    t.Run("when_name_changed_then_success", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
        require.NoError(t, err)

        err = product.UpdateName("Tea")

        require.NoError(t, err)
        require.Equal(t, "Tea", product.Name())
    })
}

func TestProductUpdateApprovedName(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Old approved", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(uuid.NewString(), "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())

    err = product.UpdateName("New approved")

    require.NoError(t, err)
    require.Equal(t, "New approved", product.Name())
    require.Equal(t, domain.ProductStatusPending, product.Status(), "товар возвращается на модерацию")
    require.Empty(t, product.ApproveReason())
}

func TestProductUpdateRejectedName(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Old rejected", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusRejected, product.Status())

    err = product.UpdateName("New rejected")

    require.NoError(t, err)
    require.Equal(t, "New rejected", product.Name())
    require.Equal(t, domain.ProductStatusPending, product.Status(), "товар возвращается на модерацию")
    require.Empty(t, product.RejectionReason())
}

func TestProductApprove(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(uuid.NewString(), "")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusApproved, product.Status())
    require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
    require.Len(t, product.EventList(), 2)
}

func TestProductApproveAgain(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(uuid.NewString(), "")
    require.NoError(t, err)
    eventCount := len(product.EventList())

    err = product.Approve(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
    require.Equal(t, eventCount, len(product.EventList()), "событие не должно быть добавлено")
    require.Equal(t, domain.ProductStatusApproved, product.Status())
}

func TestProductApproveCustomReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(uuid.NewString(), "All looks good")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusApproved, product.Status())
    require.Equal(t, domain.ProductApproveReason("All looks good"), product.ApproveReason())
}

func TestProductApproveOwnProduct(t *testing.T) {
    t.Parallel()

    ownerID := uuid.NewString()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(ownerID, "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(ownerID, "")

    require.ErrorIs(t, err, domain.ErrSelfModeration)
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Len(t, product.EventList(), 1)
}

func TestProductReject(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusRejected, product.Status())
    require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
    require.Len(t, product.EventList(), 2)
}

func TestProductRejectCustomReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Wrong category")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusRejected, product.Status())
    require.Equal(t, domain.ProductRejectionReason("Wrong category"), product.RejectionReason())
}

func TestProductRejectShortReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Short")

    require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Len(t, product.EventList(), 1)
}

func TestProductSecondRejectShortReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Первое отклонение с причиной")
    require.NoError(t, err)

    err = product.UpdateName("CoffeeFixed")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Второе отклонение коротко")

    require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
}

func TestProductSecondRejectLongReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Первое отклонение с причиной")
    require.NoError(t, err)

    err = product.UpdateName("CoffeeFixed")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "Причина отклонения должна содержать не менее пятидесяти символов.")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusRejected, product.Status())
}

func TestProductRejectAgain(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(uuid.NewString(), "")
    require.NoError(t, err)
    eventCount := len(product.EventList())

    err = product.Reject(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
    require.Equal(t, eventCount, len(product.EventList()), "событие не должно быть добавлено")
    require.Equal(t, domain.ProductStatusRejected, product.Status())
}

func TestProductCreateAutoApprove(t *testing.T) {
    t.Parallel()

    t.Run("when_cat_name_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Кот", "", "", 0, 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("when_dog_name_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Собака", "", "", 0, 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("when_regular_name_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Empty(t, product.ApproveReason())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("when_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Кот", "", "", 6000, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Empty(t, product.ApproveReason())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("when_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Кот", "", "", 5000, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })
}

func TestProductEventList(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    require.Len(t, product.EventList(), 1)

    product.CleanEventList()

    require.Empty(t, product.EventList())
}

func TestProductDelete(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusDeleted, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductDeleteAgain(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "")
    require.NoError(t, err)
    eventCount := len(product.EventList())

    err = product.Delete(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
    require.Equal(t, eventCount, len(product.EventList()), "событие не должно быть добавлено")
    require.Equal(t, domain.ProductStatusDeleted, product.Status())
}

func TestProductRestore(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusDeleted, product.Status())

    product.Restore(uuid.NewString())

    require.NotEqual(t, domain.ProductStatusDeleted, product.Status())
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Len(t, product.EventList(), 3)
}

func TestProductBlock(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block(uuid.NewString(), "")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusBlocked, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductUnblock(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block(uuid.NewString(), "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusBlocked, product.Status())

    product.Unblock(uuid.NewString())

    require.NotEqual(t, domain.ProductStatusBlocked, product.Status())
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Len(t, product.EventList(), 3)
}

func TestProductBlockWithReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block(uuid.NewString(), "Violates policy")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusBlocked, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductBlockDeleted(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "")
    require.NoError(t, err)

    err = product.Block(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
    require.Equal(t, domain.ProductStatusDeleted, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductDeleteWithReason(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "No longer needed")
    require.NoError(t, err)

    require.Equal(t, domain.ProductStatusDeleted, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductDeleteBlocked(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block(uuid.NewString(), "")
    require.NoError(t, err)

    err = product.Delete(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductBlocked)
    require.Equal(t, domain.ProductStatusBlocked, product.Status())
    require.Len(t, product.EventList(), 2)
}

func TestProductExists(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)
    require.False(t, product.Exists())

    product.MarkExists()

    require.True(t, product.Exists())
}

func TestProductNameNormalization(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "  Coffee  ", "", "", 0, 0, 0, false, "")

        require.NoError(t, err)
        require.Equal(t, "Coffee", product.Name())
    })

    t.Run("when_update_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "")
        require.NoError(t, err)

        err = product.UpdateName("  Green   Tea  ")

        require.NoError(t, err)
        require.Equal(t, "Green Tea", product.Name())
    })

    t.Run("when_create_with_only_spaces_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "   ", "", "", 0, 0, 0, false, "")

        require.ErrorIs(t, err, domain.ErrProductNameRequired)
    })
}

func TestProductCreateCategory(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "Beverages", "", 0, 0, 0, false, "")
    require.NoError(t, err)

    require.Equal(t, "Beverages", product.Category())
}

func TestProductCreateDescription(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "Fresh beans", 0, 0, 0, false, "")
    require.NoError(t, err)

    require.Equal(t, "Fresh beans", product.Description())
}

func TestProductCreatePrice(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 199, 0, 0, false, "")
    require.NoError(t, err)

    require.Equal(t, uint64(199), product.Price())
}

func TestProductCreateQuantity(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 42, 0, false, "")
    require.NoError(t, err)

    require.Equal(t, uint64(42), product.Quantity())
}

func TestProductCreateLowStockThreshold(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 20, 10, false, "")
    require.NoError(t, err)

    require.Equal(t, uint64(10), product.LowStockThreshold())
}

func TestProductCreateIdempotencyKey(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 0, 0, false, "key-42")
    require.NoError(t, err)

    require.Equal(t, "key-42", product.IdempotencyKey())
}

func TestProductFraudKeywordAutoReject(t *testing.T) {
    t.Parallel()

    t.Run("when_free_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Free", "", "Получите подарок бесплатно при покупке", 0, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
    })

    t.Run("when_guarantee_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Guarantee", "", "Гарантия 100% на все товары", 0, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
    })

    t.Run("when_no_keyword_then_not_auto_rejected", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Clean", "", "Обычное описание", 0, 0, 0, false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusPending, product.Status())
    })
}

func TestProductFraudAutoRejectedCannotApprove(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    err = product.Create(uuid.NewString(), "NoManual", "", "Товар бесплатно", 0, 0, 0, false, "")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusRejected, product.Status())

    err = product.Approve(uuid.NewString(), "")

    require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
}

func TestProductCreateRequirePriceQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_price_zero_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 0, 100, 0, true, "")

        require.ErrorIs(t, err, domain.ErrProductPriceRequired)
    })

    t.Run("when_quantity_zero_then_error", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 100, 0, 0, true, "")

        require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
    })

    t.Run("when_price_and_quantity_positive_then_success", func(t *testing.T) {
        t.Parallel()

        product, err := domain.NewProduct(uuid.NewString())
        require.NoError(t, err)

        err = product.Create(uuid.NewString(), "Coffee", "", "", 100, 50, 0, true, "")

        require.NoError(t, err)
    })
}

func TestProductNameTooLong(t *testing.T) {
    t.Parallel()

    product, err := domain.NewProduct(uuid.NewString())
    require.NoError(t, err)

    longName := "A" + strings.Repeat("x", 200)

    err = product.Create(uuid.NewString(), longName, "", "", 0, 0, 0, false, "")

    require.ErrorIs(t, err, domain.ErrProductNameTooLong)
}
