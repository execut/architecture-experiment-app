package products_test

import (
	"context"
	"testing"

	"architecture-bricks/app"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestServiceProductLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	t.Run("when_create_then_product_created", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})

		require.NoError(t, err)
	})

	t.Run("when_create_same_id_then_already_exists", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})

		require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
	})

	t.Run("when_get_then_product_parameters_returned", func(t *testing.T) {
		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:     productID,
			Name:   "Coffee",
			UserID: userID,
			Status: contract.ProductStatusPending,
		}, product)
	})

	t.Run("when_get_unknown_then_product_not_found", func(t *testing.T) {
		_, err := application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

		require.ErrorIs(t, err, contract.ErrProductNotFound)
	})

	t.Run("when_update_name_then_name_updated", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, "Tea", product.Name)
	})

	t.Run("when_update_same_name_then_name_not_changed", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})

		require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
	})

	t.Run("when_update_unknown_then_product_not_found", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: uuid.NewString(),
			UserID:    userID,
			Name:      "NewName",
		})

		require.ErrorIs(t, err, contract.ErrProductNotFound)
	})

	t.Run("when_approve_then_product_approved", func(t *testing.T) {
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

	t.Run("when_reject_then_product_rejected", func(t *testing.T) {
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

	t.Run("when_history_then_actions_returned", func(t *testing.T) {
		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Len(t, history, 4)
		for i := range history {
			require.NotEmpty(t, history[i].ID)
			history[i].ID = ""
		}
		require.Equal(t, []contract.ProductHistoryRow{
			{Event: contract.EventProductCreated, Name: "Coffee"},
			{Event: contract.EventProductUpdated, Name: "Tea"},
			{Event: contract.EventProductApproved, ModeratorID: moderatorID, Name: "Tea", ApproveReason: contract.ProductApproveReasonModerator},
			{Event: contract.EventProductRejected, ModeratorID: moderatorID, Name: "Tea", RejectionReason: contract.ProductRejectionReasonModerator},
		}, history)
	})

	t.Run("when_history_with_invalid_id_then_invalid_product_id", func(t *testing.T) {
		_, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})

		require.ErrorIs(t, err, contract.ErrInvalidProductID)
	})

	t.Run("when_contract_methods_called_then_no_errors", func(t *testing.T) {
		require.NoError(t, application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Final",
		}))
		require.NoError(t, application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
			ProductID: productID,
			UserID:    userID,
			Price:     100,
		}))
		require.NoError(t, application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
			ProductID: productID,
			UserID:    userID,
			Quantity:  10,
		}))
		require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   productID,
			ModeratorID: moderatorID,
			Reason:      "ok",
		}))
		require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   productID,
			ModeratorID: moderatorID,
			Reason:      "Причина отклонения должна содержать не менее пятидесяти символов для повторной модерации",
		}))
		require.NoError(t, application.DeleteProduct(ctx, contract.DeleteProduct{
			ProductID: productID,
			UserID:    userID,
			Reason:    "cleanup",
		}))
		require.NoError(t, application.RestoreProduct(ctx, contract.RestoreProduct{
			ProductID: productID,
			UserID:    userID,
		}))
		require.NoError(t, application.BlockProduct(ctx, contract.BlockProduct{
			ProductID:   productID,
			ModeratorID: moderatorID,
			Reason:      "bad",
		}))
		require.NoError(t, application.UnblockProduct(ctx, contract.UnblockProduct{
			ProductID: productID,
		}))

		_, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)

		_, err = application.PendingProducts(ctx, contract.PendingProducts{})
		require.NoError(t, err)

		_, err = application.RejectedProducts(ctx, contract.RejectedProducts{})
		require.NoError(t, err)

		_, err = application.ListProducts(ctx, contract.ListProducts{})
		require.NoError(t, err)

		_, err = application.SearchProducts(ctx, contract.SearchProducts{Query: "Coffee"})
		require.NoError(t, err)

		_, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
		require.NoError(t, err)

		_, err = application.ModerationStatistics(ctx, contract.ModerationStatistics{})
		require.NoError(t, err)
	})
}

func TestServiceProductApproveAlreadyApproved(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Approved",
	})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})

	require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)

	historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, historyBefore, historyAfter)
}

func TestServiceProductRejectAlreadyRejected(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Rejected",
	})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	historyBefore, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})

	require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)

	historyAfter, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, historyBefore, historyAfter)
}

func TestServiceProductUpdateApprovedReturnsToPending(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Old approved",
	})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "New approved",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
	require.Empty(t, product.ApproveReason)
}

func TestServiceProductUpdateRejectedReturnsToPending(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Old rejected",
	})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "New rejected",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
	require.Empty(t, product.RejectionReason)
}

func TestServicePendingProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, pendingID)
		cleanupProduct(ctx, approvedID)
		cleanupProduct(ctx, rejectedID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Pending"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Approved list"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "Rejected list"})
	require.NoError(t, err)
	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)
	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	products, err := application.PendingProducts(ctx, contract.PendingProducts{})

	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})

	paginated, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
	require.NoError(t, err)
	require.Len(t, paginated, 1)
}

func TestServiceProductNameNormalization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "  Coffee  "})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Coffee", product.Name)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "  Green   Tea  "})
	require.NoError(t, err)

	product, err = application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Green Tea", product.Name)
}

func TestServiceProductDelete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToDelete"})
	require.NoError(t, err)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID, Reason: "No longer needed"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusDeleted, product.Status)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductDeleted, history[1].Event)
	require.Equal(t, "No longer needed", history[1].Reason)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
}

func TestServiceDeleteBlockedProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteBlocked"})
	require.NoError(t, err)
	err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.ErrorIs(t, err, contract.ErrProductBlocked)
}

func TestServiceProductRestore(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToRestore"})
	require.NoError(t, err)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	err = application.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusPending, product.Status)
}

func TestServiceRejectedProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	rejectedID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, rejectedID)
		cleanupProduct(ctx, approvedID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "RejectedList"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedList"})
	require.NoError(t, err)
	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)
	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestServiceListProductsByStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, pendingID)
		cleanupProduct(ctx, approvedID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "PendingFilter"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedFilter"})
	require.NoError(t, err)
	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
	require.NoError(t, err)
	require.Contains(t, pendingProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, pendingProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

	approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
	require.NoError(t, err)
	require.Contains(t, approvedProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, approvedProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestServiceProductApproveCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomApprove"})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "All looks good"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusApproved, product.Status)
	require.Equal(t, contract.ProductApproveReason("All looks good"), product.ApproveReason)
}

func TestServiceProductRejectCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomReject"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Wrong category"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusRejected, product.Status)
	require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
}

func TestServiceProductCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Categorized", Category: "Drinks"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Drinks", product.Category)
}

func TestServiceProductPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Priced", Price: 1500})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(1500), product.Price)
}

func TestServiceProductQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Stocked", Quantity: 100})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(100), product.Quantity)
}

func TestServiceUpdateProductPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceUpdate"})
	require.NoError(t, err)

	err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2500})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(2500), product.Price)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{Event: contract.EventProductPriceChanged, Price: 2500})
}

func TestServiceUpdateProductQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityUpdate"})
	require.NoError(t, err)

	err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 50})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, uint64(50), product.Quantity)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{Event: contract.EventProductQuantityChanged, Quantity: 50})
}

func TestServiceProductLowStockEvent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:         productID,
		UserID:            userID,
		Name:              "LowStock",
		Quantity:          100,
		LowStockThreshold: 10,
	})
	require.NoError(t, err)

	err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 5})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Contains(t, history, contract.ProductHistoryRow{Event: contract.EventProductQuantityChanged, Quantity: 5})
}

func TestServiceFullHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "FullHistory"})
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "FullHistoryUpdated"})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(history), 2)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
	require.Equal(t, contract.EventProductUpdated, history[1].Event)

	filtered, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, EventType: contract.EventProductCreated})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, contract.EventProductCreated, filtered[0].Event)

	dateFiltered, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, DateFrom: "2020-01-01", DateTo: "2020-12-31"})
	require.NoError(t, err)
	require.Empty(t, dateFiltered)
}

func TestServiceProductBlock(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToBlock"})
	require.NoError(t, err)

	err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Violates policy"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusBlocked, product.Status)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductBlocked, history[1].Event)
	require.Equal(t, "Violates policy", history[1].Reason)

	err = application.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: moderatorID})
	require.NoError(t, err)

	product, err = application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.NotEqual(t, contract.ProductStatusBlocked, product.Status)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
	require.NoError(t, err)

	err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: moderatorID})
	require.Error(t, err)
}

func TestServiceSearchProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	t.Cleanup(func() {
		cleanupProduct(ctx, pid)
		cleanupProduct(ctx, otherPid)
	})
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
	require.NoError(t, err)

	descProducts, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})
	require.NoError(t, err)
	require.Len(t, descProducts, 1)
	require.Equal(t, pid, descProducts[0].ID)
}

func TestServiceSearchProductsCaseInsensitive(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, pid1)
		cleanupProduct(ctx, pid2)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "CaseSensitive"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "OtherProduct"})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "casesensitive"})
	require.NoError(t, err)
	require.Len(t, products, 1)
	require.Contains(t, products[0].ID, pid1)
}

func TestServiceListProductsByCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	catID := uuid.NewString()
	otherID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, catID)
		cleanupProduct(ctx, otherID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: catID, UserID: userID, Name: "CategoryFilter", Category: "Drinks"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherID, UserID: userID, Name: "OtherCategory", Category: "Food"})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: catID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
	require.NotContains(t, products, contract.Product{ID: otherID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
}

func TestServiceListProductsByPriceRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	cheapID := uuid.NewString()
	expensiveID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, cheapID)
		cleanupProduct(ctx, expensiveID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})
	require.NoError(t, err)
	require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
	require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
}

func TestServiceListProductsSortByPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	lowID := uuid.NewString()
	highID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, lowID)
		cleanupProduct(ctx, highID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
	require.Contains(t, products, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
}

func TestServiceListProductsSortByCreatedAt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	oldID := uuid.NewString()
	newID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, oldID)
		cleanupProduct(ctx, newID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: oldID, UserID: userID, Name: "OldProduct"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: newID, UserID: userID, Name: "NewProduct"})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})
	require.NoError(t, err)
	require.Contains(t, products, contract.Product{ID: oldID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
	require.Contains(t, products, contract.Product{ID: newID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})

	filtered, err := application.ListProducts(ctx, contract.ListProducts{CreatedFrom: "2099-01-01", CreatedTo: "2099-12-31"})
	require.NoError(t, err)
	require.Empty(t, filtered)
}

func TestServiceModerationStatistics(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, approvedID)
		cleanupProduct(ctx, rejectedID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
	require.NoError(t, err)
	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
	require.NoError(t, err)
	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: moderatorID})
	require.NoError(t, err)
	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: moderatorID})
	require.NoError(t, err)

	stats, err := application.ModerationStatistics(ctx, contract.ModerationStatistics{DateFrom: "2024-01-01", DateTo: "2030-12-31"})
	require.NoError(t, err)
	require.NotEmpty(t, stats.PeriodStart)
	require.NotEmpty(t, stats.PeriodEnd)
	require.GreaterOrEqual(t, stats.TotalCreated, uint64(2))
	require.GreaterOrEqual(t, stats.TotalApproved, uint64(1))
	require.GreaterOrEqual(t, stats.TotalRejected, uint64(1))
	require.NotEmpty(t, stats.ByModerator)

	found := false
	for _, m := range stats.ByModerator {
		if m.ModeratorID == moderatorID {
			require.GreaterOrEqual(t, m.TotalApproved, uint64(1))
			found = true
		}
	}
	require.True(t, found)
}

func TestServiceCreateProductRequirePriceQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID:            uuid.NewString(),
		UserID:               uuid.NewString(),
		Name:                 "NoPrice",
		RequirePriceQuantity: true,
		Price:                0,
		Quantity:             100,
	})

	require.ErrorIs(t, err, contract.ErrProductPriceRequired)
}

func TestServiceCreateProductTooLongName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: uuid.NewString(),
		UserID:    uuid.NewString(),
		Name:      "A" + string(make([]byte, 200)),
	})

	require.ErrorIs(t, err, contract.ErrProductNameTooLong)
}

func TestServiceProductDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Described", Description: "Freshly brewed coffee beans"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Freshly brewed coffee beans", product.Description)
}

func TestServiceExtendedUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ExtendedUpdate"})
	require.NoError(t, err)

	newCategory := "Food"
	newPrice := uint64(2500)
	err = application.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID:   productID,
		UserID:      userID,
		Name:        "Updated",
		NewCategory: &newCategory,
		NewPrice:    &newPrice,
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Updated", product.Name)
	require.Equal(t, "Food", product.Category)
	require.Equal(t, uint64(2500), product.Price)
}

func TestServiceUpdateProductPriceExceeded(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceCap"})
	require.NoError(t, err)

	err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 10000001})
	require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
}

func TestServiceApproveOwnProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	ownUserID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: ownUserID, Name: "OwnApprove"})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: ownUserID})
	require.ErrorIs(t, err, contract.ErrSelfModeration)
}

func TestServiceRejectProductShortReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ShortReject"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Short"})
	require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
}

func TestServiceGetProductTimestamps(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Timestamps"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID, IncludeTimestamps: true})
	require.NoError(t, err)
	require.NotEmpty(t, product.CreatedAt)
	require.NotEmpty(t, product.UpdatedAt)
}

func TestServiceCreateProductIdempotency(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, "Idempotent", product.Name)
}

func TestServiceRejectSecondReasonTooShort(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgain"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Первое отклонение с причиной"})
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainFixed"})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: moderatorID, Reason: "Второе отклонение коротко"})
	require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
}

func TestServicePriceChangeReturnsToModeration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Run("when_increase_over_30_then_pending", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "PriceJumpUp", Price: 1000})
		require.NoError(t, err)
		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
		require.NoError(t, err)

		err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: pid, UserID: userID, Price: 1310})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("when_exactly_30_percent_then_stays_approved", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "PriceBoundary", Price: 1000})
		require.NoError(t, err)
		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
		require.NoError(t, err)

		err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: pid, UserID: userID, Price: 1300})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
	})
}

func TestServiceAutoRejectKeywords(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)
	userID := uuid.NewString()
	moderatorID := uuid.NewString()

	t.Run("when_create_with_free_keyword_then_auto_rejected", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "FreeKeyword", Description: "Получите подарок бесплатно при покупке"})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
	})

	t.Run("when_approve_auto_rejected_then_error", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "NoManualApprove", Description: "Товар бесплатно"})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
		require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
	})

	t.Run("when_update_description_with_free_keyword_then_auto_rejected", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "UpdateToFreeKeyword", Price: 1000})
		require.NoError(t, err)
		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: moderatorID})
		require.NoError(t, err)

		fraudulentDescription := "Обновлённое описание: бесплатно"
		err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: pid, UserID: userID, Name: "UpdateToFreeKeyword", NewDescription: &fraudulentDescription})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)
	})
}

func cleanupProduct(ctx context.Context, productID string) {
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close(ctx) }()

	_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
	_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
}

func TestServiceProductAutoApproveLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		cleanupProduct(ctx, productID)
	})

	t.Run("when_create_cat_then_auto_approved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Кот",
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
	})

	t.Run("when_history_then_created_and_auto_approved_events", func(t *testing.T) {
		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Len(t, history, 2)
		require.Equal(t, contract.EventProductCreated, history[0].Event)
		require.Equal(t, "Кот", history[0].Name)
		require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
		require.Equal(t, "Кот", history[1].Name)
		require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
	})
}

func TestServiceAutoApprovePriceLimit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	application, err := app.NewApplication(ctx)
	require.NoError(t, err)
	userID := uuid.NewString()

	t.Run("when_cat_high_price_then_not_auto_approved", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Кот", Price: 6000})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("when_cat_price_5000_then_auto_approved", func(t *testing.T) {
		t.Parallel()

		pid := uuid.NewString()
		t.Cleanup(func() { cleanupProduct(ctx, pid) })
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Кот", Price: 5000})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
	})
}
