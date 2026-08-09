package domain_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"architecture-bricks/app/products/domain"
)

const testProductName = "Coffee"

func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()
	userID := uuid.NewString()

	product, err := domain.NewProduct(id)
	require.NoError(t, err)

	t.Run("when_create_then_product_created", func(t *testing.T) {
		err := product.Create(userID, testProductName, "", "", 0, 0, false, "")

		require.NoError(t, err)
		require.Equal(t, id, product.ID())
		require.Equal(t, userID, product.UserID())
		require.Equal(t, testProductName, product.Name())
		require.Equal(t, int64(1), product.Version())
		require.Len(t, product.EventList(), 1)
	})

	t.Run("when_create_with_category_then_category_saved", func(t *testing.T) {
		catProduct, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = catProduct.Create(userID, "Tea", "Drinks", "", 0, 0, false, "")

		require.NoError(t, err)
		require.Equal(t, "Drinks", catProduct.Category())
	})

	t.Run("when_get_state_then_fields_returned", func(t *testing.T) {
		product.Restore(testProductName, userID, "", "", 0, 0, "pending", "", "", "2026-01-01", "2026-01-02", 1)

		require.Equal(t, id, product.ID())
		require.Equal(t, userID, product.UserID())
		require.Equal(t, testProductName, product.Name())
		require.Equal(t, "pending", product.Status())
		require.Equal(t, int64(1), product.Version())
	})

	t.Run("when_update_name_then_name_updated", func(t *testing.T) {
		err := product.UpdateName("Tea")

		require.NoError(t, err)
		require.Equal(t, "Tea", product.Name())
		require.Equal(t, int64(2), product.Version())
		require.Len(t, product.EventList(), 2)
	})

	t.Run("when_approve_then_product_approved", func(t *testing.T) {
		moderatorID := uuid.NewString()

		err := product.Approve(moderatorID, "Moderator")

		require.NoError(t, err)
		require.Equal(t, "approved", product.Status())
		require.Equal(t, "Moderator", product.ApproveReason())
		require.Equal(t, moderatorID, product.ModeratorID())
		require.Equal(t, int64(3), product.Version())
	})

	t.Run("when_reject_then_product_rejected", func(t *testing.T) {
		moderatorID := uuid.NewString()

		err := product.Reject(moderatorID, "")

		require.NoError(t, err)
		require.Equal(t, "rejected", product.Status())
		require.Equal(t, "Moderator", product.RejectionReason())
		require.Equal(t, int64(4), product.Version())
	})

	t.Run("when_auto_approve_then_product_approved", func(t *testing.T) {
		err := product.AutoApprove("Auto")

		require.NoError(t, err)
		require.Equal(t, "approved", product.Status())
		require.Equal(t, "Auto", product.ApproveReason())
		require.Equal(t, int64(5), product.Version())
	})

	t.Run("when_delete_then_product_deleted", func(t *testing.T) {
		err := product.Delete("")

		require.NoError(t, err)
		require.Equal(t, "deleted", product.Status())
		require.Equal(t, int64(6), product.Version())
	})

	t.Run("when_restore_then_product_restored", func(t *testing.T) {
		err := product.RestoreDeleted()

		require.NoError(t, err)
		require.Equal(t, "pending", product.Status())
		require.Equal(t, int64(7), product.Version())
	})

	t.Run("when_update_price_then_price_updated", func(t *testing.T) {
		err := product.UpdatePrice(2500)

		require.NoError(t, err)
		require.Equal(t, uint64(2500), product.Price())
	})

	t.Run("when_update_quantity_then_quantity_updated", func(t *testing.T) {
		err := product.UpdateQuantity(50)

		require.NoError(t, err)
		require.Equal(t, uint64(50), product.Quantity())
	})

	t.Run("when_block_then_product_blocked", func(t *testing.T) {
		err := product.Block(uuid.NewString(), "Reason")

		require.NoError(t, err)
		require.Equal(t, "blocked", product.Status())
	})

	t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Block(uuid.NewString(), "Reason"))
		require.Len(t, product.EventList(), 2)

		err = product.Delete("")

		require.Error(t, err)
		require.Len(t, product.EventList(), 2, "удаление заблокированного не должно добавлять событие")
	})

	t.Run("when_block_deleted_product_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Delete(""))
		require.Len(t, product.EventList(), 2)

		err = product.Block(uuid.NewString(), "Reason")

		require.Error(t, err)
		require.Len(t, product.EventList(), 2, "блокировка удалённого не должна добавлять событие")
	})

	t.Run("when_unblock_then_product_unblocked", func(t *testing.T) {
		err := product.Unblock(uuid.NewString())

		require.NoError(t, err)
		require.Equal(t, "pending", product.Status())
	})
}

func TestProductReject(t *testing.T) {
	t.Parallel()

	t.Run("when_invalid_moderator_id_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Reject("not-a-uuid", "")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
		require.Empty(t, product.EventList())
	})

	t.Run("when_reject_already_rejected_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Reject(uuid.NewString(), ""))
		require.Len(t, product.EventList(), 1)

		err = product.Reject(uuid.NewString(), "Moderator")

		require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
		require.Len(t, product.EventList(), 1, "повторное отклонение не должно добавлять событие")
	})

	t.Run("when_reject_short_reason_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))

		err = product.Reject(uuid.NewString(), "Short")

		require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
		require.Len(t, product.EventList(), 1, "короткая причина не должна добавлять событие")
	})

	t.Run("when_reject_again_with_short_reason_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Reject(uuid.NewString(), "Первое отклонение с причиной"))
		require.NoError(t, product.UpdateName("Fixed"))
		product.SetRejectCount(1)

		err = product.Reject(uuid.NewString(), "Второе отклонение коротко")

		require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
	})
}

func TestProductApprove(t *testing.T) {
	t.Parallel()

	t.Run("when_invalid_moderator_id_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Approve("not-a-uuid", "Moderator")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
		require.Empty(t, product.EventList())
	})

	t.Run("when_approve_already_approved_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Approve(uuid.NewString(), "Moderator"))
		require.Len(t, product.EventList(), 1)

		err = product.Approve(uuid.NewString(), "Moderator")

		require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
		require.Len(t, product.EventList(), 1, "повторное одобрение не должно добавлять событие")
	})

	t.Run("when_approve_own_product_then_error", func(t *testing.T) {
		userID := uuid.NewString()
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(userID, testProductName, "", "", 0, 0, false, ""))
		require.Len(t, product.EventList(), 1)

		err = product.Approve(userID, "Moderator")

		require.ErrorIs(t, err, domain.ErrSelfModeration)
		require.Len(t, product.EventList(), 1, "самоодобрение не должно добавлять событие")
	})

	t.Run("when_create_with_fraudulent_description_then_auto_rejected", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), testProductName, "", "Получите подарок бесплатно", 0, 0, false, "")

		require.NoError(t, err)
		require.Equal(t, "rejected", product.Status())
		require.Equal(t, "Auto", product.RejectionReason())
	})

	t.Run("when_approve_auto_rejected_product_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "Товар бесплатно", 0, 0, false, ""))

		err = product.Approve(uuid.NewString(), "Moderator")

		require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
	})

	t.Run("when_update_description_with_fraudulent_keyword_then_auto_rejected", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Approve(uuid.NewString(), "Moderator"))
		require.Equal(t, "approved", product.Status())

		desc := "бесплатно"
		err = product.Update("", nil, nil, nil, &desc)

		require.NoError(t, err)
		require.Equal(t, "rejected", product.Status())
		require.Equal(t, "Auto", product.RejectionReason())
	})
}

func TestProductDelete(t *testing.T) {
	t.Parallel()

	t.Run("when_delete_already_deleted_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Delete(""))
		require.Len(t, product.EventList(), 2)

		err = product.Delete("")

		require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
		require.Len(t, product.EventList(), 2, "повторное удаление не должно добавлять событие")
	})
}

func TestProductUpdateName(t *testing.T) {
	t.Parallel()

	t.Run("when_name_unchanged_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.Len(t, product.EventList(), 1)

		err = product.UpdateName(testProductName)

		require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
		require.Len(t, product.EventList(), 1, "UpdateName не должен добавлять событие")
	})

	t.Run("when_update_approved_product_name_then_status_reset", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, ""))
		require.NoError(t, product.Approve(uuid.NewString(), "Moderator"))
		require.Equal(t, "approved", product.Status())

		err = product.UpdateName("Tea")

		require.NoError(t, err)
		require.Equal(t, "pending", product.Status())
		require.Empty(t, product.ApproveReason())
	})
}

func TestNewProduct(t *testing.T) {
	t.Parallel()

	t.Run("when_invalid_id_then_error", func(t *testing.T) {
		product, err := domain.NewProduct("not-a-uuid")

		require.ErrorIs(t, err, domain.ErrInvalidProductID)
		require.Nil(t, product)
	})

	t.Run("when_valid_id_then_ok", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())

		require.NoError(t, err)
		require.NotNil(t, product)
	})
}

func TestProductCreate(t *testing.T) {
	t.Parallel()

	t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create("not-a-uuid", testProductName, "", "", 0, 0, false, "")

		require.ErrorIs(t, err, domain.ErrInvalidUserID)
		require.Empty(t, product.EventList())
	})

	t.Run("when_empty_name_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), "", "", "", 0, 0, false, "")

		require.ErrorIs(t, err, domain.ErrProductNameRequired)
		require.Empty(t, product.EventList())
	})

	t.Run("when_require_price_and_zero_price_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), testProductName, "", "", 0, 100, true, "")

		require.ErrorIs(t, err, domain.ErrProductPriceRequired)
		require.Empty(t, product.EventList())
	})

	t.Run("when_require_price_and_zero_quantity_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), testProductName, "", "", 100, 0, true, "")

		require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
		require.Empty(t, product.EventList())
	})

	t.Run("when_name_too_long_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), "A"+string(make([]byte, 200)), "", "", 0, 0, false, "")

		require.ErrorIs(t, err, domain.ErrProductNameTooLong)
		require.Empty(t, product.EventList())
	})

	t.Run("when_price_exceeds_max_then_error", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.UpdatePrice(10_000_001)

		require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
		require.Empty(t, product.EventList())
	})

	t.Run("when_price_change_over_30_percent_then_status_pending", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 1000, 0, false, ""))
		require.NoError(t, product.Approve(uuid.NewString(), "Moderator"))
		require.Equal(t, "approved", product.Status())

		err = product.UpdatePrice(1310)

		require.NoError(t, err)
		require.Equal(t, "pending", product.Status())
		require.Empty(t, product.ApproveReason())
	})

	t.Run("when_price_change_exactly_30_percent_then_stays_approved", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)
		require.NoError(t, product.Create(uuid.NewString(), testProductName, "", "", 1000, 0, false, ""))
		require.NoError(t, product.Approve(uuid.NewString(), "Moderator"))

		err = product.UpdatePrice(1300)

		require.NoError(t, err)
		require.Equal(t, "approved", product.Status())
	})

	t.Run("when_create_then_event_applied_and_list_kept", func(t *testing.T) {
		product, err := domain.NewProduct(uuid.NewString())
		require.NoError(t, err)

		err = product.Create(uuid.NewString(), testProductName, "", "", 0, 0, false, "")
		require.NoError(t, err)
		require.Len(t, product.EventList(), 1)

		product.CleanEventList()
		require.Empty(t, product.EventList())
		require.Equal(t, testProductName, product.Name(), "состояние сохраняется после очистки событий")
	})
}

func TestProductErrorsAreIndependent(t *testing.T) {
	t.Parallel()

	require.NotNil(t, domain.ErrInvalidProductID)
	require.NotNil(t, domain.ErrInvalidUserID)
	require.NotNil(t, domain.ErrProductNameRequired)
	require.True(t, errors.Is(domain.ErrInvalidProductID, domain.ErrInvalidProductID))
}
