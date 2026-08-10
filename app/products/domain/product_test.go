package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    t.Run("create", func(t *testing.T) {
        err := product.Create(userID, "Coffee", "", 0, 0, false, "")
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
        moderatorID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
        require.Equal(t, int64(3), product.Version())
    })

    t.Run("reject", func(t *testing.T) {
        moderatorID, err := domain.NewUserID(uuid.NewString())
        require.NoError(t, err)

        err = product.Reject(moderatorID, domain.ProductRejectionReason("Product rejected"), false)
        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReason("Product rejected"), product.RejectionReason())
        require.Equal(t, int64(4), product.Version())
    })
}

func TestProductUpdateNameWhenNotChangedThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.UpdateName("Coffee")

    require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
    require.Equal(t, "Coffee", product.Name())
    require.Len(t, product.EventList(), 1)
}

func TestProductCreateWhenAutoApproveNameThenAutoApproved(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Кот", "", 0, 0, false, "")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())
    require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
    require.Len(t, product.EventList(), 2)
}

func TestProductCreateWhenCatWithHighPriceThenNotAutoApproved(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Кот", "", 6000, 0, false, "")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Empty(t, product.ApproveReason())
    require.Len(t, product.EventList(), 1)
}

func TestProductCreateWhenCatWithPrice5000ThenAutoApproved(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Кот", "", 5000, 0, false, "")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())
    require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
}

func TestProductApproveWhenAlreadyApprovedThenErrorAndNoEvent(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)
    require.NoError(t, err)
    require.Len(t, product.EventList(), 2)

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)

    require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
    require.Len(t, product.EventList(), 2)
}

func TestProductApproveWhenOwnProductThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(userID, domain.ProductApproveReasonModerator)

    require.ErrorIs(t, err, domain.ErrSelfModeration)
    require.Len(t, product.EventList(), 1)
}

func TestProductRejectWhenShortReasonThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Short"), false)

    require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
}

func TestProductRejectWhenRepeatedAndShortReasonThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Первое отклонение с причиной"), false)
    require.NoError(t, err)

    err = product.UpdateName("Fixed")
    require.NoError(t, err)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Второе отклонение коротко"), true)

    require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
}

func TestProductRejectWhenAlreadyRejectedThenErrorAndNoEvent(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Product rejected"), false)
    require.NoError(t, err)
    require.Len(t, product.EventList(), 2)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Product rejected"), false)

    require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
    require.Len(t, product.EventList(), 2)
}

func TestProductUpdateNameWhenApprovedThenReturnsToPending(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Old", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())

    err = product.UpdateName("New")

    require.NoError(t, err)
    require.Equal(t, "New", product.Name())
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Empty(t, product.ApproveReason())
}

func TestProductUpdateNameWhenRejectedThenReturnsToPending(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Old", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Reject(moderatorID, domain.ProductRejectionReason("Product rejected"), false)
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusRejected, product.Status())

    err = product.UpdateName("New")

    require.NoError(t, err)
    require.Equal(t, "New", product.Name())
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Empty(t, product.RejectionReason())
}

func TestProductCreateWhenNameHasExtraSpacesThenNormalized(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "  Coffee  ", "", 0, 0, false, "")

    require.NoError(t, err)
    require.Equal(t, "Coffee", product.Name())
}

func TestProductCreateWhenRequirePriceAndZeroPriceThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "NoPrice", "", 0, 100, true, "")

    require.ErrorIs(t, err, domain.ErrProductPriceRequired)
}

func TestProductCreateWhenRequireQuantityAndZeroQuantityThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "NoQuantity", "", 100, 0, true, "")

    require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
}

func TestProductCreateWhenNameTooLongThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    longName := "A" + string(make([]byte, 200))

    err = product.Create(userID, longName, "", 0, 0, false, "")

    require.ErrorIs(t, err, domain.ErrProductNameTooLong)
}

func TestProductUpdateDetails(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Old", "OldCat", 100, 5, false, "OldDesc")
    require.NoError(t, err)

    newCategory := "Food"
    newPrice := uint64(2500)

    err = product.UpdateDetails("Updated", &newCategory, &newPrice, nil, nil)

    require.NoError(t, err)
    require.Equal(t, "Updated", product.Name())
    require.Equal(t, "Food", product.Category())
    require.Equal(t, uint64(2500), product.Price())
    require.Equal(t, "OldDesc", product.Description())
}

func TestProductUpdateNameWhenHasExtraSpacesThenNormalized(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.UpdateName("  Green   Tea  ")

    require.NoError(t, err)
    require.Equal(t, "Green Tea", product.Name())
}

func TestProductDelete(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete("reason")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusDeleted, product.Status())
    require.Equal(t, int64(2), product.Version())
}

func TestProductDeleteWhenAlreadyDeletedThenErrorAndNoEvent(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete("reason")
    require.NoError(t, err)
    require.Len(t, product.EventList(), 2)

    err = product.Delete("reason")

    require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
    require.Len(t, product.EventList(), 2)
}

func TestProductUpdatePrice(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 100, 0, false, "")
    require.NoError(t, err)
    require.Equal(t, uint64(100), product.Price())

    err = product.UpdatePrice(2500)

    require.NoError(t, err)
    require.Equal(t, uint64(2500), product.Price())
    require.Equal(t, int64(2), product.Version())
}

func TestProductUpdatePriceWhenExceedsMaxThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.UpdatePrice(10_000_001)

    require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
}

func TestProductUpdatePriceOver30PercentThenBackToPending(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 1000, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())

    err = product.UpdatePrice(1310)

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Empty(t, product.ApproveReason())
}

func TestProductUpdatePriceExactly30PercentStaysApproved(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 1000, 0, false, "")
    require.NoError(t, err)

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)
    require.NoError(t, err)

    err = product.UpdatePrice(1300)

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())
}

func TestProductCreateWhenDescriptionHasFreeKeywordThenAutoRejected(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "FreeKeyword", "", 0, 0, false, "Получите подарок бесплатно при покупке")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusRejected, product.Status())
    require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
}

func TestProductApproveWhenAutoRejectedThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    moderatorID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "NoManualApprove", "", 0, 0, false, "Товар бесплатно")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusRejected, product.Status())

    err = product.Approve(moderatorID, domain.ProductApproveReasonModerator)

    require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
}

func TestProductUpdateQuantity(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 10, false, "")
    require.NoError(t, err)
    require.Equal(t, uint64(10), product.Quantity())

    err = product.UpdateQuantity(50)

    require.NoError(t, err)
    require.Equal(t, uint64(50), product.Quantity())
    require.Equal(t, int64(2), product.Version())
}

func TestProductBlock(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block("Violates policy")

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusBlocked, product.Status())
}

func TestProductBlockWhenDeletedThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete("reason")
    require.NoError(t, err)

    err = product.Block("reason")

    require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
}

func TestProductDeleteWhenBlockedThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block("reason")
    require.NoError(t, err)

    err = product.Delete("reason")

    require.ErrorIs(t, err, domain.ErrProductBlocked)
}

func TestProductUnblock(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Block("Violates policy")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusBlocked, product.Status())

    err = product.Unblock()

    require.NoError(t, err)
    require.NotEqual(t, domain.ProductStatusBlocked, product.Status())
    require.Equal(t, domain.ProductStatusPending, product.Status())
}

func TestProductRestore(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "Coffee", "", 0, 0, false, "")
    require.NoError(t, err)

    err = product.Delete("reason")
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusDeleted, product.Status())

    err = product.Restore()

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusPending, product.Status())
}

func TestProductCreateWhenNameEmptyThenError(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    product := domain.NewProduct(id)

    err = product.Create(userID, "", "", 0, 0, false, "")

    require.ErrorIs(t, err, domain.ErrProductNameRequired)
    require.Empty(t, product.EventList())
}
