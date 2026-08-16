package domain_test

import (
    "testing"

    "architecture-bricks/app/products/domain"
    testhelper "architecture-bricks/app/products/tests_common"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
)

func TestProductAutoApprove(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    t.Run("when_cat_name_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("Кот")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("when_cat_with_high_price_then_pending", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("Кот")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(6000), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("when_cat_name_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("Кот")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        product.Create(userID, name, domain.NewProductCategory("Drinks"), domain.NewProductPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""), false, "")

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("when_dog_name_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("Собака")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        product.Create(userID, name, domain.NewProductCategory("Drinks"), domain.NewProductPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""), false, "")

        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("when_other_name_then_pending", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName(testhelper.TestProductName)
        require.NoError(t, err)

        product := domain.NewProduct(id)
        product.Create(userID, name, domain.NewProductCategory("Drinks"), domain.NewProductPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""), false, "")

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Len(t, product.EventList(), 1)
    })
}

func TestProductCreateRequirePriceQuantity(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName("NoPrice")
    require.NoError(t, err)

    t.Run("when_zero_price_and_required_then_error", func(t *testing.T) {
        t.Parallel()

        product := domain.NewProduct(id)

        err := product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(0), domain.NewProductQuantity(100), domain.NewProductDescription(""), true, "")

        require.ErrorIs(t, err, domain.ErrProductPriceRequired)
    })

    t.Run("when_zero_quantity_and_required_then_error", func(t *testing.T) {
        t.Parallel()

        product := domain.NewProduct(id)

        err := product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(0), domain.NewProductDescription(""), true, "")

        require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
    })
}

func TestProductApproveOwnProduct(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName("OwnApprove")
    require.NoError(t, err)

    product := domain.NewProduct(id)
    err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")
    require.NoError(t, err)

    err = product.Approve(userID.String(), domain.ProductApproveReasonModerator)

    require.ErrorIs(t, err, domain.ErrSelfModeration)
}

func TestProductBlockDeleted(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName("BlockDeleted")
    require.NoError(t, err)

    product := domain.NewProduct(id)
    err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")
    require.NoError(t, err)

    err = product.Delete("")
    require.NoError(t, err)

    err = product.Block("reason")

    require.ErrorIs(t, err, domain.ErrProductNotDeleted)
}

func TestProductDeleteBlocked(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName("DeleteBlocked")
    require.NoError(t, err)

    product := domain.NewProduct(id)
    err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription(""), false, "")
    require.NoError(t, err)

    err = product.Block("reason")
    require.NoError(t, err)

    err = product.Delete("reason")

    require.ErrorIs(t, err, domain.ErrProductBlocked)
}

func TestProductAutoRejectByKeyword(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    t.Run("when_free_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("FreeKeyword")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription("Получите подарок бесплатно при покупке"), false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
    })

    t.Run("when_guarantee_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("GuaranteeKeyword")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription("Гарантия 100% на все товары"), false, "")
        require.NoError(t, err)

        require.Equal(t, domain.ProductStatusRejected, product.Status())
    })

    t.Run("when_approve_auto_rejected_then_error", func(t *testing.T) {
        t.Parallel()

        name, err := domain.NewProductName("NoManualApprove")
        require.NoError(t, err)

        product := domain.NewProduct(id)
        err = product.Create(userID, name, domain.NewProductCategory(""), domain.NewProductPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription("Товар бесплатно"), false, "")
        require.NoError(t, err)

        err = product.Approve("moderator", domain.ProductApproveReasonModerator)

        require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
    })
}

func TestProductRenameResetsModeration(t *testing.T) {
    t.Parallel()

    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName("Old")
    require.NoError(t, err)

    product := domain.NewProduct(id)
    product.Create(userID, name, domain.NewProductCategory("Drinks"), domain.NewProductPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""), false, "")
    err = product.Approve("moderator", domain.ProductApproveReasonModerator)
    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusApproved, product.Status())

    newName, err := domain.NewProductName("New")
    require.NoError(t, err)

    err = product.Update(newName, product.Category(), product.Price(), product.Quantity(), product.Description())

    require.NoError(t, err)
    require.Equal(t, domain.ProductStatusPending, product.Status())
    require.Equal(t, domain.ProductApproveReason(""), product.ApproveReason())
    require.Equal(t, newName, product.Name())
}

func TestProductLifecycle(t *testing.T) {
    id, err := domain.NewProductID(uuid.NewString())
    require.NoError(t, err)

    userID, err := domain.NewUserID(uuid.NewString())
    require.NoError(t, err)

    name, err := domain.NewProductName(testhelper.TestProductName)
    require.NoError(t, err)

    product := domain.NewProduct(id)

    t.Run("create", func(t *testing.T) {
        product.Create(userID, name, domain.NewProductCategory("Drinks"), domain.NewProductPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""), false, "")

        require.Equal(t, id, product.ID())
        require.Equal(t, userID, product.UserID())
        require.Equal(t, name, product.Name())
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, 1, product.Version().Value())
        require.Len(t, product.EventList(), 1)
    })
    t.Run("clean_events", func(t *testing.T) {
        product.CleanEventList()

        require.Empty(t, product.EventList())
    })

    t.Run("rename", func(t *testing.T) {
        newName, err := domain.NewProductName("Tea")
        require.NoError(t, err)

        err = product.Update(newName, product.Category(), product.Price(), product.Quantity(), product.Description())

        require.NoError(t, err)
        require.Equal(t, newName, product.Name())
        require.Equal(t, 2, product.Version().Value())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("rename_same_name", func(t *testing.T) {
        sameName := product.Name()

        err := product.Update(sameName, product.Category(), product.Price(), product.Quantity(), product.Description())

        require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
        require.Equal(t, 2, product.Version().Value())
        require.Len(t, product.EventList(), 1)
    })

    t.Run("approve", func(t *testing.T) {
        err := product.Approve("moderator", domain.ProductApproveReasonModerator)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusApproved, product.Status())
        require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
        require.Equal(t, 3, product.Version().Value())
        require.Len(t, product.EventList(), 2)
    })

    t.Run("approve_again", func(t *testing.T) {
        err := product.Approve("moderator", domain.ProductApproveReasonModerator)

        require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
        require.Len(t, product.EventList(), 2)
    })

    t.Run("reject", func(t *testing.T) {
        err := product.Reject("moderator", domain.ProductRejectionReasonModerator)

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusRejected, product.Status())
        require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
        require.Equal(t, 4, product.Version().Value())
        require.Len(t, product.EventList(), 3)
    })

    t.Run("reject_again", func(t *testing.T) {
        err := product.Reject("moderator", domain.ProductRejectionReasonModerator)

        require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
        require.Len(t, product.EventList(), 3)
    })

    t.Run("delete", func(t *testing.T) {
        err := product.Delete("")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusDeleted, product.Status())
        require.Equal(t, 5, product.Version().Value())
        require.Len(t, product.EventList(), 4)
    })

    t.Run("delete_again", func(t *testing.T) {
        err := product.Delete("")

        require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
        require.Len(t, product.EventList(), 4)
    })

    t.Run("restore", func(t *testing.T) {
        err := product.Restore()

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, 6, product.Version().Value())
        require.Len(t, product.EventList(), 5)
    })

    t.Run("restore_non_deleted", func(t *testing.T) {
        err := product.Restore()

        require.ErrorIs(t, err, domain.ErrProductNotDeleted)
        require.Len(t, product.EventList(), 5)
    })

    t.Run("update_price", func(t *testing.T) {
        err := product.UpdatePrice(domain.NewProductPrice(2500))

        require.NoError(t, err)
        require.Equal(t, uint64(2500), product.Price().Value())
        require.Equal(t, 7, product.Version().Value())
        require.Len(t, product.EventList(), 6)
    })

    t.Run("update_quantity", func(t *testing.T) {
        product.UpdateQuantity(domain.NewProductQuantity(50))

        require.Equal(t, uint64(50), product.Quantity().Value())
        require.Equal(t, 8, product.Version().Value())
        require.Len(t, product.EventList(), 7)
    })

    t.Run("block", func(t *testing.T) {
        err := product.Block("Violates policy")

        require.NoError(t, err)
        require.Equal(t, domain.ProductStatusBlocked, product.Status())
        require.Equal(t, 9, product.Version().Value())
        require.Len(t, product.EventList(), 8)
    })

    t.Run("unblock", func(t *testing.T) {
        product.Unblock()

        require.Equal(t, domain.ProductStatusPending, product.Status())
        require.Equal(t, 10, product.Version().Value())
        require.Len(t, product.EventList(), 9)
    })
}
