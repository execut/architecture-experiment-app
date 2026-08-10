package domain_test

import (
	"testing"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()
	userID := uuid.NewString()

	productID, err := domain.NewProductID(id)
	require.NoError(t, err)

	user, err := domain.NewUser(userID)
	require.NoError(t, err)

	product := domain.NewProduct(productID)

	t.Run("create", func(t *testing.T) {
		err := product.Create("Coffee", user, domain.NewProductCategory("drinks"), testPrice(100), domain.NewProductQuantity(5), domain.NewProductDescription(""))
		require.NoError(t, err)

		require.Equal(t, id, product.ID())
		require.Equal(t, userID, product.UserID())
		require.Equal(t, "Coffee", product.Name())
		require.Equal(t, "drinks", product.Category())
		require.Equal(t, uint64(100), product.Price())
		require.Equal(t, uint64(5), product.Quantity())
		require.Equal(t, domain.ProductStatusPending, product.Status())
		require.Len(t, product.EventList(), 1)
	})

	t.Run("rename", func(t *testing.T) {
		err := product.Rename("Tea", user)
		require.NoError(t, err)

		require.Equal(t, "Tea", product.Name())
		require.Equal(t, domain.ProductStatusPending, product.Status())
		require.Len(t, product.EventList(), 2)
	})

	t.Run("approve", func(t *testing.T) {
		moderator, err := domain.NewModerator(uuid.NewString())
		require.NoError(t, err)

		err = product.Approve(moderator, "")
		require.NoError(t, err)

		require.Equal(t, domain.ProductStatusApproved, product.Status())
		require.Equal(t, domain.ProductApproveReasonModerator, product.ApproveReason())
		require.Len(t, product.EventList(), 3)
	})

	t.Run("reject", func(t *testing.T) {
		moderator, err := domain.NewModerator(uuid.NewString())
		require.NoError(t, err)

		err = product.Reject(moderator, "")
		require.NoError(t, err)

		require.Equal(t, domain.ProductStatusRejected, product.Status())
		require.Equal(t, domain.ProductRejectionReasonModerator, product.RejectionReason())
		require.Equal(t, domain.ProductApproveReason(""), product.ApproveReason())
		require.Len(t, product.EventList(), 4)
	})

	t.Run("auto_approve", func(t *testing.T) {
		err := product.Rename("Кот", user)
		require.NoError(t, err)

		require.Equal(t, domain.ProductStatusApproved, product.Status())
		require.Equal(t, domain.ProductApproveReasonAuto, product.ApproveReason())
		require.Len(t, product.EventList(), 6)
	})

	t.Run("delete", func(t *testing.T) {
		err := product.Delete("")
		require.NoError(t, err)

		require.Equal(t, domain.ProductStatusDeleted, product.Status())
		require.Len(t, product.EventList(), 7)
	})

	t.Run("restore", func(t *testing.T) {
		product.Restore()

		require.Equal(t, domain.ProductStatusPending, product.Status())
		require.Len(t, product.EventList(), 8)
	})

	t.Run("update_price", func(t *testing.T) {
		product.UpdatePrice(testPrice(999))

		require.Equal(t, uint64(999), product.Price())
		require.Len(t, product.EventList(), 9)
	})

	t.Run("update_quantity", func(t *testing.T) {
		product.UpdateQuantity(domain.NewProductQuantity(50))

		require.Equal(t, uint64(50), product.Quantity())
		require.Len(t, product.EventList(), 10)
	})

	t.Run("block", func(t *testing.T) {
		moderator, err := domain.NewModerator(uuid.NewString())
		require.NoError(t, err)

		err = product.Block(moderator, "")
		require.NoError(t, err)
		require.Equal(t, domain.ProductStatusBlocked, product.Status())
		require.Len(t, product.EventList(), 11)
	})

	t.Run("unblock", func(t *testing.T) {
		moderator, err := domain.NewModerator(uuid.NewString())
		require.NoError(t, err)

		product.Unblock(moderator)

		require.Equal(t, domain.ProductStatusPending, product.Status())
		require.Len(t, product.EventList(), 12)
	})

	t.Run("update_category", func(t *testing.T) {
		product.UpdateCategory(domain.NewProductCategory("food"))

		require.Equal(t, "food", product.Category())
		require.Len(t, product.EventList(), 13)
	})

	t.Run("update_description", func(t *testing.T) {
		product.UpdateDescription(domain.NewProductDescription("fresh"))

		require.Equal(t, "fresh", product.Description())
		require.Len(t, product.EventList(), 14)
	})

	t.Run("clean_event_list", func(t *testing.T) {
		product.CleanEventList()
		require.Empty(t, product.EventList())
	})
}

func TestProductDeleteWhenAlreadyDeletedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Delete(""))
	product.CleanEventList()

	err = product.Delete("")
	require.ErrorIs(t, err, domain.ErrProductAlreadyDeleted)
	require.Empty(t, product.EventList())
}

func TestProductRenameWhenNameNotChangedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)

	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()

	err = product.Rename("Coffee", user)
	require.ErrorIs(t, err, domain.ErrProductNameNotChanged)
	require.Empty(t, product.EventList())
}

func TestProductCreateWhenNameRequiredThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)

	err = product.Create("  ", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription(""))
	require.ErrorIs(t, err, domain.ErrProductNameRequired)
	require.Empty(t, product.EventList())
}

func TestProductApproveWhenAlreadyApprovedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Approve(moderator, ""))
	product.CleanEventList()

	err = product.Approve(moderator, "")
	require.ErrorIs(t, err, domain.ErrProductAlreadyApproved)
	require.Empty(t, product.EventList())
}

func TestProductRejectWhenAlreadyRejectedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Reject(moderator, ""))
	product.CleanEventList()

	err = product.Reject(moderator, "")
	require.ErrorIs(t, err, domain.ErrProductAlreadyRejected)
	require.Empty(t, product.EventList())
}

func TestProductRenameApprovedResetsToPending(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Old approved", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Approve(moderator, ""))
	product.CleanEventList()

	err = product.Rename("New approved", user)
	require.NoError(t, err)

	require.Equal(t, "New approved", product.Name())
	require.Equal(t, domain.ProductStatusPending, product.Status())
	require.Equal(t, domain.ProductApproveReason(""), product.ApproveReason())
}

func TestProductApproveWithCustomReason(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))

	err = product.Approve(moderator, "All looks good")
	require.NoError(t, err)

	require.Equal(t, domain.ProductStatusApproved, product.Status())
	require.Equal(t, domain.ProductApproveReason("All looks good"), product.ApproveReason())
}

func TestProductRejectWithCustomReason(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))

	err = product.Reject(moderator, "Wrong category")
	require.NoError(t, err)

	require.Equal(t, domain.ProductStatusRejected, product.Status())
	require.Equal(t, domain.ProductRejectionReason("Wrong category"), product.RejectionReason())
}

func TestProductApproveOwnProductThenError(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(userID)
	require.NoError(t, err)

	moderator, err := domain.NewModerator(userID)
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()

	err = product.Approve(moderator, "")
	require.ErrorIs(t, err, domain.ErrSelfModeration)
	require.Empty(t, product.EventList())
}

func TestProductRejectWhenReasonTooShortThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()

	err = product.Reject(moderator, "Short")
	require.ErrorIs(t, err, domain.ErrRejectReasonTooShort)
	require.Empty(t, product.EventList())
}

func TestProductBlockWhenDeletedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Delete(""))
	product.CleanEventList()

	err = product.Block(moderator, "reason")
	require.ErrorIs(t, err, domain.ErrProductCannotBeBlocked)
	require.Empty(t, product.EventList())
}

func TestProductDeleteWhenBlockedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(0), domain.NewProductQuantity(0), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Block(moderator, "reason"))
	product.CleanEventList()

	err = product.Delete("reason")
	require.ErrorIs(t, err, domain.ErrProductCannotBeDeleted)
	require.Empty(t, product.EventList())
}

func TestProductAutoApproveHighPriceNotApplied(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Кот", user, domain.NewProductCategory(""), testPrice(6000), domain.NewProductQuantity(1), domain.NewProductDescription("")))

	require.Equal(t, domain.ProductStatusPending, product.Status())
	require.Equal(t, domain.ProductApproveReason(""), product.ApproveReason())
	require.Len(t, product.EventList(), 1)
}

func TestProductUpdatePriceLargeChangeResetsToPending(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(1000), domain.NewProductQuantity(1), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Approve(moderator, ""))
	product.CleanEventList()

	product.UpdatePrice(testPrice(1310))

	require.Equal(t, uint64(1310), product.Price())
	require.Equal(t, domain.ProductStatusPending, product.Status())
	require.Equal(t, domain.ProductApproveReason(""), product.ApproveReason())
}

func TestProductUpdatePriceExact30PercentStaysApproved(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("Coffee", user, domain.NewProductCategory(""), testPrice(1000), domain.NewProductQuantity(1), domain.NewProductDescription("")))
	product.CleanEventList()
	require.NoError(t, product.Approve(moderator, ""))
	product.CleanEventList()

	product.UpdatePrice(testPrice(1300))

	require.Equal(t, domain.ProductStatusApproved, product.Status())
}

func TestProductAutoRejectFraudulentKeyword(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("FreeKeyword", user, domain.NewProductCategory(""), testPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription("Получите подарок бесплатно")))

	require.Equal(t, domain.ProductStatusRejected, product.Status())
	require.Equal(t, domain.ProductRejectionReasonAuto, product.RejectionReason())
}

func TestProductApproveAutoRejectedThenError(t *testing.T) {
	t.Parallel()

	productID, err := domain.NewProductID(uuid.NewString())
	require.NoError(t, err)

	user, err := domain.NewUser(uuid.NewString())
	require.NoError(t, err)

	moderator, err := domain.NewModerator(uuid.NewString())
	require.NoError(t, err)

	product := domain.NewProduct(productID)
	require.NoError(t, product.Create("NoManualApprove", user, domain.NewProductCategory(""), testPrice(100), domain.NewProductQuantity(1), domain.NewProductDescription("Товар бесплатно")))
	product.CleanEventList()

	err = product.Approve(moderator, "")
	require.ErrorIs(t, err, domain.ErrProductCannotBeApproved)
	require.Empty(t, product.EventList())
}
