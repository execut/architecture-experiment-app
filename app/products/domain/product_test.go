package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	var product *domain.Product
	var id domain.ProductID

	t.Run("when_create_product_then_created", func(t *testing.T) {
		var err error

		id, err = domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product = domain.NewProduct(id)
		product.Create(name, userID, "Drinks", domain.NewPrice(1500), domain.NewQuantity(100), "Fresh")

		require.Equal(t, id.String(), product.ID().String())
		require.Equal(t, name.String(), product.Name().String())
		require.Equal(t, userID.String(), product.UserID().String())
		require.Equal(t, domain.StatusPending, product.Status())
		require.Equal(t, domain.Category("Drinks"), product.Category())
		require.Equal(t, uint64(1500), product.Price().Value())
		require.Equal(t, uint64(100), product.Quantity().Value())
		require.Equal(t, domain.Description("Fresh"), product.Description())
		require.Equal(t, 1, product.Version().Value())
		require.Len(t, product.EventList(), 1)
	})

	t.Run("when_update_name_then_name_updated", func(t *testing.T) {
		newName, err := domain.NewName("Tea")
		require.NoError(t, err)

		err = product.UpdateName(newName)

		require.NoError(t, err)
		require.Equal(t, "Tea", product.Name().String())
		require.Equal(t, 2, product.Version().Value())
		require.Len(t, product.EventList(), 2)
	})

	t.Run("when_approve_then_approved", func(t *testing.T) {
		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		err = product.Approve(moderatorID, domain.ApproveReasonModerator)

		require.NoError(t, err)
		require.Equal(t, domain.StatusApproved, product.Status())
		require.Equal(t, domain.ApproveReasonModerator, product.ApproveReason())
		require.Equal(t, 3, product.Version().Value())
	})

	t.Run("when_reject_then_rejected", func(t *testing.T) {
		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		err = product.Reject(moderatorID, domain.RejectionReasonModerator)

		require.NoError(t, err)
		require.Equal(t, domain.StatusRejected, product.Status())
		require.Equal(t, domain.RejectionReasonModerator, product.RejectionReason())
		require.Equal(t, 4, product.Version().Value())
	})

	t.Run("when_delete_then_deleted", func(t *testing.T) {
		err := product.Delete("")

		require.NoError(t, err)
		require.Equal(t, domain.StatusDeleted, product.Status())
		require.Equal(t, 5, product.Version().Value())
	})

	t.Run("when_restore_then_pending", func(t *testing.T) {
		product.Restore()

		require.Equal(t, domain.StatusPending, product.Status())
		require.Equal(t, 6, product.Version().Value())
	})

	t.Run("when_update_price_then_price_updated", func(t *testing.T) {
		product.UpdatePrice(domain.NewPrice(2500))

		require.Equal(t, uint64(2500), product.Price().Value())
		require.Equal(t, 7, product.Version().Value())
	})

	t.Run("when_update_quantity_then_quantity_updated", func(t *testing.T) {
		product.UpdateQuantity(domain.NewQuantity(50))

		require.Equal(t, uint64(50), product.Quantity().Value())
		require.Equal(t, 8, product.Version().Value())
	})

	t.Run("when_block_then_blocked", func(t *testing.T) {
		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		err = product.Block(moderatorID, "reason")

		require.NoError(t, err)
		require.Equal(t, domain.StatusBlocked, product.Status())
		require.Equal(t, 9, product.Version().Value())
	})

	t.Run("when_unblock_then_pending", func(t *testing.T) {
		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		product.Unblock(moderatorID)

		require.Equal(t, domain.StatusPending, product.Status())
		require.Equal(t, 10, product.Version().Value())
	})

	t.Run("when_clean_event_list_then_empty", func(t *testing.T) {
		require.Len(t, product.EventList(), 10)

		product.CleanEventList()

		require.Empty(t, product.EventList())
	})
}

func TestProductUpdateNameNotChanged(t *testing.T) {
	t.Parallel()

	t.Run("when_update_same_name_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")

		err = product.UpdateName(name)

		require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
	})
}

func TestProductExtendedUpdate(t *testing.T) {
	t.Parallel()

	t.Run("when_extended_update_then_fields_updated", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Old")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "Drinks", domain.NewPrice(100), domain.NewQuantity(10), "old desc")

		newName, err := domain.NewName("Updated")
		require.NoError(t, err)
		newCategory := domain.Category("Food")
		newPrice := domain.NewPrice(2500)
		newQuantity := domain.NewQuantity(50)
		newDescription := domain.Description("new desc")

		err = product.Update(newName, &newCategory, &newPrice, &newQuantity, &newDescription)

		require.NoError(t, err)
		require.Equal(t, "Updated", product.Name().String())
		require.Equal(t, domain.Category("Food"), product.Category())
		require.Equal(t, uint64(2500), product.Price().Value())
		require.Equal(t, uint64(50), product.Quantity().Value())
		require.Equal(t, domain.Description("new desc"), product.Description())
	})

	t.Run("when_extended_update_no_changes_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")

		err = product.Update(name, nil, nil, nil, nil)

		require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
	})
}

func TestProductAutoApprove(t *testing.T) {
	t.Parallel()

	t.Run("when_auto_approve_then_approved", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Кот")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		product.ApproveAuto()

		require.Equal(t, domain.StatusApproved, product.Status())
		require.Equal(t, domain.ApproveReasonAuto, product.ApproveReason())
	})

	t.Run("when_cat_name_then_auto_approvable", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Кот")
		require.NoError(t, err)

		require.True(t, domain.IsAutoApprovable(name, domain.NewPrice(5000)))
	})

	t.Run("when_dog_name_then_auto_approvable", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Собака")
		require.NoError(t, err)

		require.True(t, domain.IsAutoApprovable(name, domain.NewPrice(100)))
	})

	t.Run("when_other_name_then_not_auto_approvable", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		require.False(t, domain.IsAutoApprovable(name, domain.NewPrice(100)))
	})

	t.Run("when_high_price_then_not_auto_approvable", func(t *testing.T) {
		t.Parallel()

		name, err := domain.NewName("Кот")
		require.NoError(t, err)

		require.False(t, domain.IsAutoApprovable(name, domain.NewPrice(6000)))
	})
}

func TestProductApproveAlreadyApproved(t *testing.T) {
	t.Parallel()

	t.Run("when_approve_approved_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Approve(moderatorID, domain.ApproveReasonModerator)
		require.NoError(t, err)

		err = product.Approve(moderatorID, domain.ApproveReasonModerator)

		require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
	})
}

func TestProductApproveOwnProduct(t *testing.T) {
	t.Parallel()

	t.Run("when_approve_own_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")

		err = product.Approve(userID, domain.ApproveReasonModerator)

		require.ErrorIs(t, err, domain.ErrSelfModeration)
	})
}

func TestProductRejectAlreadyRejected(t *testing.T) {
	t.Parallel()

	t.Run("when_reject_rejected_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Reject(moderatorID, domain.RejectionReasonModerator)
		require.NoError(t, err)

		err = product.Reject(moderatorID, domain.RejectionReasonModerator)

		require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
	})
}

func TestProductDeleteAlreadyDeleted(t *testing.T) {
	t.Parallel()

	t.Run("when_delete_deleted_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Delete("")
		require.NoError(t, err)

		err = product.Delete("")

		require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
	})
}

func TestProductBlockDeleted(t *testing.T) {
	t.Parallel()

	t.Run("when_block_deleted_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Delete("")
		require.NoError(t, err)

		err = product.Block(moderatorID, "reason")

		require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
	})
}

func TestProductDeleteBlocked(t *testing.T) {
	t.Parallel()

	t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Block(moderatorID, "reason")
		require.NoError(t, err)

		err = product.Delete("")

		require.ErrorIs(t, err, domain.ErrProductBlocked)
	})
}

func TestProductPriceChangeModeration(t *testing.T) {
	t.Parallel()

	t.Run("when_approved_price_jump_over_30_then_pending", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(1000), domain.NewQuantity(0), "")
		err = product.Approve(moderatorID, domain.ApproveReasonModerator)
		require.NoError(t, err)
		require.Equal(t, domain.StatusApproved, product.Status())

		product.UpdatePrice(domain.NewPrice(1310))

		require.Equal(t, domain.StatusPending, product.Status())
		require.Empty(t, product.ApproveReason())
	})

	t.Run("when_approved_price_exact_30_then_stays_approved", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(1000), domain.NewQuantity(0), "")
		err = product.Approve(moderatorID, domain.ApproveReasonModerator)
		require.NoError(t, err)

		product.UpdatePrice(domain.NewPrice(1300))

		require.Equal(t, domain.StatusApproved, product.Status())
	})
}

func TestProductAutoReject(t *testing.T) {
	t.Parallel()

	t.Run("when_auto_reject_then_rejected_auto", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		product.AutoReject()

		require.Equal(t, domain.StatusRejected, product.Status())
		require.Equal(t, domain.RejectionReasonAuto, product.RejectionReason())
	})

	t.Run("when_free_keyword_then_auto_rejectable", func(t *testing.T) {
		t.Parallel()

		require.True(t, domain.IsAutoRejectable(domain.Description("Получите подарок бесплатно")))
	})

	t.Run("when_guarantee_keyword_then_auto_rejectable", func(t *testing.T) {
		t.Parallel()

		require.True(t, domain.IsAutoRejectable(domain.Description("Гарантия 100%")))
	})

	t.Run("when_clean_description_then_not_auto_rejectable", func(t *testing.T) {
		t.Parallel()

		require.False(t, domain.IsAutoRejectable(domain.Description("Обычное описание")))
	})

	t.Run("when_approve_auto_rejected_then_cannot_be_approved", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Coffee")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		product.AutoReject()

		err = product.Approve(moderatorID, domain.ApproveReasonModerator)

		require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
	})
}

func TestValidateRequiredPriceQuantity(t *testing.T) {
	t.Parallel()

	t.Run("when_price_zero_then_price_required", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRequiredPriceQuantity(domain.NewPrice(0), domain.NewQuantity(100))

		require.ErrorIs(t, err, domain.ErrProductPriceRequired)
	})

	t.Run("when_quantity_zero_then_quantity_required", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRequiredPriceQuantity(domain.NewPrice(100), domain.NewQuantity(0))

		require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
	})

	t.Run("when_both_present_then_no_error", func(t *testing.T) {
		t.Parallel()

		err := domain.ValidateRequiredPriceQuantity(domain.NewPrice(100), domain.NewQuantity(10))

		require.NoError(t, err)
	})
}

func TestProductUpdateApprovedResetsToPending(t *testing.T) {
	t.Parallel()

	t.Run("when_update_approved_product_name_then_pending", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Old")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Approve(moderatorID, domain.ApproveReasonModerator)
		require.NoError(t, err)
		require.Equal(t, domain.StatusApproved, product.Status())

		newName, err := domain.NewName("New")
		require.NoError(t, err)

		err = product.UpdateName(newName)

		require.NoError(t, err)
		require.Equal(t, domain.StatusPending, product.Status())
		require.Empty(t, product.ApproveReason())
		require.Equal(t, "New", product.Name().String())
	})
}

func TestProductUpdateRejectedResetsToPending(t *testing.T) {
	t.Parallel()

	t.Run("when_update_rejected_product_name_then_pending", func(t *testing.T) {
		t.Parallel()

		id, err := domain.NewProductID(uuid.NewString())
		require.NoError(t, err)

		userID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		moderatorID, err := domain.NewUserID(uuid.NewString())
		require.NoError(t, err)

		name, err := domain.NewName("Old")
		require.NoError(t, err)

		product := domain.NewProduct(id)
		product.Create(name, userID, "", domain.NewPrice(0), domain.NewQuantity(0), "")
		err = product.Reject(moderatorID, domain.RejectionReasonModerator)
		require.NoError(t, err)
		require.Equal(t, domain.StatusRejected, product.Status())

		newName, err := domain.NewName("New")
		require.NoError(t, err)

		err = product.UpdateName(newName)

		require.NoError(t, err)
		require.Equal(t, domain.StatusPending, product.Status())
		require.Empty(t, product.RejectionReason())
		require.Equal(t, "New", product.Name().String())
	})
}
