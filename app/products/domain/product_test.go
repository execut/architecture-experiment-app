package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestProductLifecycle — обязательный unit-live-тест жизненного цикла агрегата.
func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()
	userID := uuid.NewString()

	product, err := domain.NewProduct(id, userID, "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	t.Run("create", func(t *testing.T) {
		require.Equal(t, id, product.ID())
		require.Equal(t, userID, product.UserID())
		require.Equal(t, "Coffee", product.Name())
		require.Equal(t, "pending", product.Status())
		require.Equal(t, 1, product.Version())
		require.Len(t, product.EventList(), 1)
		require.Equal(t, "product_created", product.EventList()[0].Type)
		require.Equal(t, "Coffee", product.EventList()[0].Name)
	})

	t.Run("change_name", func(t *testing.T) {
		err := product.ChangeName("Tea")

		require.NoError(t, err)
		require.Equal(t, "Tea", product.Name())
		require.Equal(t, 2, product.Version())
		require.Len(t, product.EventList(), 2)
		require.Equal(t, "product_updated", product.EventList()[1].Type)
		require.Equal(t, "Tea", product.EventList()[1].Name)
	})

	t.Run("approve", func(t *testing.T) {
		err := product.Approve(uuid.NewString(), "")

		require.NoError(t, err)
		require.Equal(t, "approved", product.Status())
		require.Equal(t, "Moderator", product.ApproveReason())
		require.Equal(t, 3, product.Version())
		require.Len(t, product.EventList(), 3)
		require.Equal(t, "product_approved", product.EventList()[2].Type)
		require.Equal(t, "Moderator", product.EventList()[2].ApproveReason)
	})

	t.Run("reject", func(t *testing.T) {
		err := product.Reject(uuid.NewString(), "", false)

		require.NoError(t, err)
		require.Equal(t, "rejected", product.Status())
		require.Equal(t, "Moderator", product.RejectionReason())
		require.Equal(t, 4, product.Version())
		require.Len(t, product.EventList(), 4)
		require.Equal(t, "product_rejected", product.EventList()[3].Type)
		require.Equal(t, "Moderator", product.EventList()[3].RejectionReason)
	})
}

func TestNewProduct_when_invalid_id_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct("not-a-uuid", uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrInvalidProductID)
}

func TestNewProduct_when_invalid_user_id_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), "not-a-uuid", "Coffee", "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestNewProduct_when_empty_name_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "", "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrProductNameRequired)
}

func TestNewProduct_when_category_then_category_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "Drinks", 0, 0, 0, "", false, "")

	require.NoError(t, err)
	require.Equal(t, "Drinks", product.Category())
}

func TestNewProduct_when_price_then_price_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 1500, 0, 0, "", false, "")

	require.NoError(t, err)
	require.Equal(t, uint64(1500), product.Price())
}

func TestNewProduct_when_quantity_then_quantity_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 10, 0, "", false, "")

	require.NoError(t, err)
	require.Equal(t, uint64(10), product.Quantity())
}

func TestNewProduct_when_low_stock_threshold_then_threshold_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 5, "", false, "")

	require.NoError(t, err)
	require.Equal(t, uint64(5), product.LowStockThreshold())
}

func TestNewProduct_when_require_price_and_zero_price_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 100, 0, "", true, "")

	require.ErrorIs(t, err, domain.ErrProductPriceRequired)
}

func TestNewProduct_when_require_quantity_and_zero_quantity_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 100, 0, 0, "", true, "")

	require.ErrorIs(t, err, domain.ErrProductQuantityRequired)
}

func TestNewProduct_when_require_price_and_valid_then_created(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 100, 50, 0, "", true, "")

	require.NoError(t, err)
	require.Equal(t, uint64(100), product.Price())
	require.Equal(t, uint64(50), product.Quantity())
}

func TestNewProduct_when_description_then_description_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "Fresh beans", false, "")

	require.NoError(t, err)
	require.Equal(t, "Fresh beans", product.Description())
}

func TestChangePrice_when_price_exceeds_max_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.ChangePrice(10_000_001)

	require.ErrorIs(t, err, domain.ErrProductPriceExceeded)
}

func TestApprove_when_auto_rejected_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "Товар бесплатно", false, "")
	require.NoError(t, err)
	product.AutoRejectIfSuspicious()
	require.Equal(t, "rejected", product.Status())
	require.Equal(t, "Auto", product.RejectionReason())

	err = product.Approve(uuid.NewString(), "")

	require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
}

func TestAutoRejectIfSuspicious_when_free_keyword_then_rejected(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "Получите подарок бесплатно при покупке", false, "")
	require.NoError(t, err)

	product.AutoRejectIfSuspicious()

	require.Equal(t, "rejected", product.Status())
	require.Equal(t, "Auto", product.RejectionReason())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_rejected", product.EventList()[1].Type)
}

func TestAutoRejectIfSuspicious_when_clean_description_then_not_rejected(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "Свежие зёрна", false, "")
	require.NoError(t, err)

	product.AutoRejectIfSuspicious()

	require.Equal(t, "pending", product.Status())
}

func TestApprove_when_moderator_owns_product_then_error(t *testing.T) {
	t.Parallel()

	ownerID := uuid.NewString()
	product, err := domain.NewProduct(uuid.NewString(), ownerID, "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Approve(ownerID, "")

	require.ErrorIs(t, err, domain.ErrSelfModeration)
}

func TestReject_when_moderator_owns_product_then_error(t *testing.T) {
	t.Parallel()

	ownerID := uuid.NewString()
	product, err := domain.NewProduct(uuid.NewString(), ownerID, "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject(ownerID, "", false)

	require.ErrorIs(t, err, domain.ErrSelfModeration)
}

func TestReject_when_reason_too_short_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject(uuid.NewString(), "Short", false)

	require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
}

func TestReject_when_repeat_and_reason_too_short_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject(uuid.NewString(), "Короткая причина", true)

	require.ErrorIs(t, err, domain.ErrSecondRejectReasonTooShort)
}

func TestNewProduct_when_idempotency_key_then_key_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "key-42")

	require.NoError(t, err)
	require.Equal(t, "key-42", product.IdempotencyKey())
}

func TestNewProduct_when_name_too_long_then_error(t *testing.T) {
	t.Parallel()

	longName := "A" + string(make([]byte, 200))

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), longName, "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrProductNameTooLong)
}

func TestNewProduct_when_name_has_invalid_chars_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coff@ee", "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrProductNameInvalidChars)
}

func TestChangeName_when_name_too_long_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	longName := "A" + string(make([]byte, 200))

	err = product.ChangeName(longName)

	require.ErrorIs(t, err, domain.ErrProductNameTooLong)
}

func TestNewProduct_when_whitespace_name_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "   ", "", 0, 0, 0, "", false, "")

	require.ErrorIs(t, err, domain.ErrProductNameRequired)
}

func TestNewProduct_when_name_has_extra_spaces_then_normalized(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "  Coffee  ", "", 0, 0, 0, "", false, "")

	require.NoError(t, err)
	require.Equal(t, "Coffee", product.Name())
}

func TestChangeName_when_name_has_extra_spaces_then_normalized(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.ChangeName("  Green   Tea  ")

	require.NoError(t, err)
	require.Equal(t, "Green Tea", product.Name())
}

func TestMarkDeleted_then_status_deleted(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.MarkDeleted("No longer needed")

	require.NoError(t, err)
	require.Equal(t, "deleted", product.Status())
	require.Equal(t, 2, product.Version())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_deleted", product.EventList()[1].Type)
	require.Equal(t, "No longer needed", product.EventList()[1].Reason)
}

func TestMarkDeleted_when_already_deleted_then_error_and_history_not_changed(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.MarkDeleted(""))
	historyBefore := len(product.EventList())

	err = product.MarkDeleted("")

	require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
	require.Len(t, product.EventList(), historyBefore)
	require.Equal(t, "deleted", product.Status())
}

func TestMarkDeleted_when_blocked_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Block(uuid.NewString(), ""))

	err = product.MarkDeleted("")

	require.ErrorIs(t, err, domain.ErrProductBlocked)
}

func TestRestore_then_status_pending(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.MarkDeleted(""))

	err = product.Restore()

	require.NoError(t, err)
	require.Equal(t, "pending", product.Status())
	require.Equal(t, 3, product.Version())
	require.Len(t, product.EventList(), 3)
	require.Equal(t, "product_restored", product.EventList()[2].Type)
}

func TestChangePrice_then_price_changed(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 1000, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.ChangePrice(2500)

	require.NoError(t, err)
	require.Equal(t, uint64(2500), product.Price())
	require.Equal(t, 2, product.Version())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_price_changed", product.EventList()[1].Type)
	require.Equal(t, uint64(2500), product.EventList()[1].Price)
}

func TestChangePrice_when_increase_over_30_percent_then_returns_to_moderation(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 1000, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Approve(uuid.NewString(), ""))

	err = product.ChangePrice(1310)

	require.NoError(t, err)
	require.Equal(t, "pending", product.Status())
	require.Empty(t, product.ApproveReason())
}

func TestChangePrice_when_increase_exactly_30_percent_then_stays_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 1000, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Approve(uuid.NewString(), ""))

	err = product.ChangePrice(1300)

	require.NoError(t, err)
	require.Equal(t, "approved", product.Status())
}

func TestChangePrice_when_decrease_over_30_percent_then_returns_to_moderation(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 1000, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Approve(uuid.NewString(), ""))

	err = product.ChangePrice(690)

	require.NoError(t, err)
	require.Equal(t, "pending", product.Status())
	require.Empty(t, product.ApproveReason())
}

func TestChangeQuantity_then_quantity_changed(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 10, 0, "", false, "")
	require.NoError(t, err)

	err = product.ChangeQuantity(50)

	require.NoError(t, err)
	require.Equal(t, uint64(50), product.Quantity())
	require.Equal(t, 2, product.Version())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_quantity_changed", product.EventList()[1].Type)
	require.Equal(t, uint64(50), product.EventList()[1].Quantity)
}

func TestBlock_then_status_blocked(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Block(uuid.NewString(), "Violates policy")

	require.NoError(t, err)
	require.Equal(t, "blocked", product.Status())
	require.Equal(t, 2, product.Version())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_blocked", product.EventList()[1].Type)
	require.Equal(t, "Violates policy", product.EventList()[1].Reason)
}

func TestBlock_when_invalid_moderator_id_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Block("not-a-uuid", "")

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestBlock_when_deleted_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.MarkDeleted(""))

	err = product.Block(uuid.NewString(), "")

	require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
}

func TestUnblock_then_status_pending(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Block(uuid.NewString(), ""))

	err = product.Unblock(uuid.NewString())

	require.NoError(t, err)
	require.Equal(t, "pending", product.Status())
	require.Equal(t, 3, product.Version())
	require.Len(t, product.EventList(), 3)
	require.Equal(t, "product_unblocked", product.EventList()[2].Type)
}

func TestUnblock_when_invalid_moderator_id_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Unblock("not-a-uuid")

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestNewExistingProduct_when_valid_data_then_product_restored(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()
	userID := uuid.NewString()

	product, err := domain.NewExistingProduct(id, userID, "Coffee", "", "", 0, 0, 0, "pending", "", "", 1, "", "")

	require.NoError(t, err)
	require.Equal(t, id, product.ID())
	require.Equal(t, userID, product.UserID())
	require.Equal(t, "Coffee", product.Name())
	require.Equal(t, "pending", product.Status())
	require.Equal(t, 1, product.Version())
}

func TestNewExistingProduct_when_timestamps_then_returned(t *testing.T) {
	t.Parallel()

	product, err := domain.NewExistingProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", "", 0, 0, 0, "pending", "", "", 1, "2024-01-01", "2024-01-02")

	require.NoError(t, err)
	require.Equal(t, "2024-01-01", product.CreatedAt())
	require.Equal(t, "2024-01-02", product.UpdatedAt())
}

func TestNewExistingProduct_when_invalid_id_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewExistingProduct("not-a-uuid", uuid.NewString(), "Coffee", "", "", 0, 0, 0, "pending", "", "", 1, "", "")

	require.ErrorIs(t, err, domain.ErrInvalidProductID)
}

func TestNewExistingProduct_when_invalid_user_id_then_error(t *testing.T) {
	t.Parallel()

	_, err := domain.NewExistingProduct(uuid.NewString(), "not-a-uuid", "Coffee", "", "", 0, 0, 0, "pending", "", "", 1, "", "")

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestChangeName_when_name_unchanged_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.ChangeName("Coffee")

	require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
	require.Equal(t, "Coffee", product.Name())
	require.Equal(t, 1, product.Version())
}

func TestChangeName_when_approved_then_returns_to_pending(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Approve(uuid.NewString(), ""))

	err = product.ChangeName("Tea")

	require.NoError(t, err)
	require.Equal(t, "Tea", product.Name())
	require.Equal(t, "pending", product.Status())
	require.Empty(t, product.ApproveReason())
}

func TestApplyUpdate_when_extended_fields_then_updated(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "Drinks", 1500, 10, 0, "desc", false, "")
	require.NoError(t, err)

	category := "Food"
	price := uint64(2500)

	err = product.ApplyUpdate("Updated", &category, &price, nil, nil)

	require.NoError(t, err)
	require.Equal(t, "Updated", product.Name())
	require.Equal(t, "Food", product.Category())
	require.Equal(t, uint64(2500), product.Price())
	require.Equal(t, 2, product.Version())
	require.Equal(t, "product_updated", product.EventList()[1].Type)
}

func TestChangeName_when_rejected_then_returns_to_pending(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)
	require.NoError(t, product.Reject(uuid.NewString(), "", false))

	err = product.ChangeName("Tea")

	require.NoError(t, err)
	require.Equal(t, "Tea", product.Name())
	require.Equal(t, "pending", product.Status())
	require.Empty(t, product.RejectionReason())
}

func TestApprove_when_invalid_moderator_id_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Approve("not-a-uuid", "")

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestApprove_when_custom_reason_then_reason_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Approve(uuid.NewString(), "All looks good")

	require.NoError(t, err)
	require.Equal(t, "approved", product.Status())
	require.Equal(t, "All looks good", product.ApproveReason())
	require.Equal(t, "All looks good", product.EventList()[1].ApproveReason)
}

func TestApprove_when_already_approved_then_error_and_history_not_changed(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Approve(uuid.NewString(), "")
	require.NoError(t, err)
	historyBefore := len(product.EventList())

	err = product.Approve(uuid.NewString(), "")

	require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
	require.Len(t, product.EventList(), historyBefore)
	require.Equal(t, "approved", product.Status())
}

func TestReject_when_invalid_moderator_id_then_error(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject("not-a-uuid", "", false)

	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestReject_when_custom_reason_then_reason_saved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject(uuid.NewString(), "Wrong category", false)

	require.NoError(t, err)
	require.Equal(t, "rejected", product.Status())
	require.Equal(t, "Wrong category", product.RejectionReason())
	require.Equal(t, "Wrong category", product.EventList()[1].RejectionReason)
}

func TestReject_when_already_rejected_then_error_and_history_not_changed(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	err = product.Reject(uuid.NewString(), "", false)
	require.NoError(t, err)
	historyBefore := len(product.EventList())

	err = product.Reject(uuid.NewString(), "", false)

	require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
	require.Len(t, product.EventList(), historyBefore)
	require.Equal(t, "rejected", product.Status())
}

func TestAutoApproveIfMatches_when_cat_name_then_auto_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Кот", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	product.AutoApproveIfMatches()

	require.Equal(t, "approved", product.Status())
	require.Equal(t, "Auto", product.ApproveReason())
	require.Equal(t, 2, product.Version())
	require.Len(t, product.EventList(), 2)
	require.Equal(t, "product_created", product.EventList()[0].Type)
	require.Equal(t, "product_auto_approved", product.EventList()[1].Type)
	require.Equal(t, "Auto", product.EventList()[1].ApproveReason)
}

func TestAutoApproveIfMatches_when_dog_name_then_auto_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Собака", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	product.AutoApproveIfMatches()

	require.Equal(t, "approved", product.Status())
	require.Equal(t, "Auto", product.ApproveReason())
}

func TestAutoApproveIfMatches_when_other_name_then_not_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Coffee", "", 0, 0, 0, "", false, "")
	require.NoError(t, err)

	product.AutoApproveIfMatches()

	require.Equal(t, "pending", product.Status())
	require.Len(t, product.EventList(), 1)
}

func TestAutoApproveIfMatches_when_cat_high_price_then_not_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Кот", "", 6000, 0, 0, "", false, "")
	require.NoError(t, err)

	product.AutoApproveIfMatches()

	require.Equal(t, "pending", product.Status())
	require.Empty(t, product.ApproveReason())
}

func TestAutoApproveIfMatches_when_cat_price_at_limit_then_approved(t *testing.T) {
	t.Parallel()

	product, err := domain.NewProduct(uuid.NewString(), uuid.NewString(), "Кот", "", 5000, 0, 0, "", false, "")
	require.NoError(t, err)

	product.AutoApproveIfMatches()

	require.Equal(t, "approved", product.Status())
	require.Equal(t, "Auto", product.ApproveReason())
}
