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

func TestProductServiceLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_product_then_created", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Coffee",
		})

		require.NoError(t, err)
	})

	t.Run("when_get_product_then_parameters_returned", func(t *testing.T) {
		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:     productID,
			Name:   "Coffee",
			UserID: userID,
			Status: contract.ProductStatusPending,
		}, product)
	})

	t.Run("when_get_missing_product_then_not_found", func(t *testing.T) {
		_, err := application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

		require.ErrorIs(t, err, contract.ErrProductNotFound)
	})

	t.Run("when_update_product_name_then_name_updated", func(t *testing.T) {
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

	t.Run("when_update_product_same_name_then_not_changed", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})

		require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
	})

	t.Run("when_update_missing_product_then_not_found", func(t *testing.T) {
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID: uuid.NewString(),
			UserID:    userID,
			Name:      "NewName",
		})

		require.ErrorIs(t, err, contract.ErrProductNotFound)
	})

	t.Run("when_approve_product_then_approved", func(t *testing.T) {
		err := application.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonModerator, product.ApproveReason)
	})

	t.Run("when_reject_product_then_rejected", func(t *testing.T) {
		err := application.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonModerator, product.RejectionReason)
	})

	t.Run("when_product_history_then_full_history", func(t *testing.T) {
		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Len(t, history, 4)
		for i := range history {
			require.NotEmpty(t, history[i].ID)
		}
		require.Equal(t, contract.EventProductCreated, history[0].Event)
		require.Equal(t, contract.EventProductUpdated, history[1].Event)
		require.Equal(t, contract.EventProductApproved, history[2].Event)
		require.Equal(t, contract.EventProductRejected, history[3].Event)
	})

	t.Run("when_create_duplicate_then_already_exists", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Tea",
		})

		require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
	})
}

func TestProductServiceApproveAlreadyApproved(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_approve_twice_then_already_approved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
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
	})
}

func TestProductServiceApproveCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_approve_with_custom_reason_then_reason_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomApprove"})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "All looks good"})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReason("All looks good"), product.ApproveReason)
	})
}

func TestProductServiceRejectCustomReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_reject_with_custom_reason_then_reason_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "CustomReject"})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Wrong category"})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
	})
}

func TestProductServiceRejectAlreadyRejected(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	moderatorID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_reject_twice_then_already_rejected", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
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
	})
}

func TestProductServiceUpdateApprovedResetsToPending(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_approved_product_then_pending", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Old approved",
		})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()})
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
	})
}

func TestProductServiceUpdateRejectedResetsToPending(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

		t.Run("when_update_rejected_product_then_pending", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Old rejected",
		})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString()})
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
	})
}

func TestProductServicePendingProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{pendingID, approvedID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{pendingID, approvedID})
	})

	t.Run("when_get_pending_then_only_pending_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "Pending"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "Approved"})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		products, err := application.PendingProducts(ctx, contract.PendingProducts{})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
		require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved", UserID: userID, Status: contract.ProductStatusApproved})
	})
}

func TestProductServiceRejectedProducts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	rejectedID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{rejectedID, approvedID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{rejectedID, approvedID})
	})

	t.Run("when_get_rejected_then_only_rejected_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "RejectedList"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedList"})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
		require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved})
	})
}

func TestProductServiceListByStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{pendingID, approvedID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{pendingID, approvedID})
	})

	t.Run("when_list_by_pending_status_then_only_pending_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pendingID, UserID: userID, Name: "PendingFilter"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "ApprovedFilter"})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		pendingProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})

		require.NoError(t, err)
		require.Contains(t, pendingProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
		require.NotContains(t, pendingProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved})

		approvedProducts, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})

		require.NoError(t, err)
		require.Contains(t, approvedProducts, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
		require.NotContains(t, approvedProducts, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
	})
}

func TestProductServiceDeleteProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_delete_product_then_deleted", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToDelete"})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusDeleted, product.Status)
	})
}

func TestProductServiceDeleteAlreadyDeleted(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_delete_twice_then_already_deleted", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DoubleDelete"})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})

		require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
	})
}

func TestProductServiceRestoreDeletedProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_restore_deleted_product_then_not_deleted", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToRestore"})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
		require.NoError(t, err)

		err = application.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
	})
}

func TestProductServiceCreateWithCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_product_with_category_then_category_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Categorized",
			Category:  "Drinks",
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, "Drinks", product.Category)
	})
}

func TestProductServiceCreateWithPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_product_with_price_then_price_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Priced",
			Price:     1500,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(1500), product.Price)
	})
}

func TestProductServiceCreateWithQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_product_with_quantity_then_quantity_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID: productID,
			UserID:    userID,
			Name:      "Stocked",
			Quantity:  100,
		})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(100), product.Quantity)
	})
}

func TestProductServiceCreateWithDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_product_with_description_then_description_saved", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Described", Description: "Freshly brewed"})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, "Freshly brewed", product.Description)
	})
}

func TestProductServiceExtendedUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_extended_update_then_fields_updated", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ExtendedUpdate"})
		require.NoError(t, err)

		newCategory := "Food"
		newPrice := uint64(2500)
		newQuantity := uint64(50)
		newDescription := "new desc"

		err = application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID:     productID,
			UserID:        userID,
			Name:          "Updated",
			NewCategory:   &newCategory,
			NewPrice:      &newPrice,
			NewQuantity:   &newQuantity,
			NewDescription: &newDescription,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, "Updated", product.Name)
		require.Equal(t, "Food", product.Category)
		require.Equal(t, uint64(2500), product.Price)
		require.Equal(t, uint64(50), product.Quantity)
		require.Equal(t, "new desc", product.Description)
	})
}

func TestProductServiceUpdatePrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_product_price_then_price_updated", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceUpdate"})
		require.NoError(t, err)

		err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2500})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(2500), product.Price)
	})
}

func TestProductServicePriceExceedsMax(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_price_exceeds_max_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceCap"})
		require.NoError(t, err)

		err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 10_000_001})

		require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
	})
}

func TestProductServiceSelfModeration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	ownUserID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_approve_own_product_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: ownUserID, Name: "OwnApprove"})
		require.NoError(t, err)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: ownUserID})

		require.ErrorIs(t, err, contract.ErrSelfModeration)
	})
}

func TestProductServiceRejectShortReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_reject_with_short_reason_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ShortReject"})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Short"})

		require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
	})
}

func TestProductServiceIncludeTimestamps(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_get_with_timestamps_then_dates_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Timestamps"})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID, IncludeTimestamps: true})

		require.NoError(t, err)
		require.NotEmpty(t, product.CreatedAt)
		require.NotEmpty(t, product.UpdatedAt)
	})
}

func TestProductServicePendingPagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{pid1, pid2})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{pid1, pid2})
	})

	t.Run("when_pending_with_limit_then_limit_applied", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "Pagination1"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "Pagination2"})
		require.NoError(t, err)

		products, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})

		require.NoError(t, err)
		require.Len(t, products, 1)
	})
}

func TestProductServiceListByCreatedDate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_list_future_created_date_then_empty", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateFilter"})
		require.NoError(t, err)

		products, err := application.ListProducts(ctx, contract.ListProducts{CreatedFrom: "2099-01-01", CreatedTo: "2099-12-31"})

		require.NoError(t, err)
		require.Empty(t, products)
	})
}

func TestProductServiceSearchDescription(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{pid, otherPid})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{pid, otherPid})
	})

	t.Run("when_search_description_then_matching_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
		require.NoError(t, err)

		products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})

		require.NoError(t, err)
		require.Len(t, products, 1)
		require.Equal(t, pid, products[0].ID)
	})
}

func TestProductServiceSearchCaseInsensitive(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{pid1, pid2})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{pid1, pid2})
	})

	t.Run("when_search_case_insensitive_then_matching_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid1, UserID: userID, Name: "CaseSensitive"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid2, UserID: userID, Name: "OtherProduct"})
		require.NoError(t, err)

		products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "casesensitive"})

		require.NoError(t, err)
		require.Len(t, products, 1)
		require.Contains(t, products[0].ID, pid1)
	})
}

func TestProductServiceHistoryFilterByEvent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_filter_history_by_event_then_filtered", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "EventFilter"})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
		require.NoError(t, err)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, EventType: contract.EventProductCreated})

		require.NoError(t, err)
		require.Len(t, history, 1)
		require.Equal(t, contract.EventProductCreated, history[0].Event)
	})
}

func TestProductServiceHistoryDateRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_history_future_date_range_then_empty", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DateRange"})
		require.NoError(t, err)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID, DateFrom: "2020-01-01", DateTo: "2020-12-31"})

		require.NoError(t, err)
		require.Empty(t, history)
	})
}

func TestProductServiceCreateIdempotency(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_with_same_idempotency_key_then_no_duplicate", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "Idempotent", IdempotencyKey: "key-42"})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, "Idempotent", product.Name)
	})
}

func TestProductServiceAutoApprovePriceLimit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	userID := uuid.NewString()

	t.Run("when_cat_high_price_then_not_auto_approved", func(t *testing.T) {
		pid := uuid.NewString()
		t.Cleanup(func() {
			_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
			_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
		})

		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Кот", Price: 6000})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
		require.Empty(t, product.ApproveReason)
	})

	t.Run("when_cat_price_5000_then_auto_approved", func(t *testing.T) {
		pid := uuid.NewString()
		t.Cleanup(func() {
			_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
			_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
		})

		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Кот", Price: 5000})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)
	})
}

func TestProductServiceSecondRejectReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_second_reject_short_reason_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "RejectAgainShort"})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Первое отклонение с причиной"})
		require.NoError(t, err)

		err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "Fixed"})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Второе отклонение коротко"})

		require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
	})
}

func TestProductServiceAutoReject(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	userID := uuid.NewString()

	t.Run("when_create_with_free_keyword_then_auto_rejected", func(t *testing.T) {
		pid := uuid.NewString()
		t.Cleanup(func() {
			_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, pid)
			_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, pid)
		})

		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "FreeKeyword", Description: "Получите подарок бесплатно"})
		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReasonAuto, product.RejectionReason)

		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: pid, ModeratorID: uuid.NewString()})

		require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
	})
}

func TestProductServiceUpdateQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_product_quantity_then_quantity_updated", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityUpdate"})
		require.NoError(t, err)

		err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 50})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(50), product.Quantity)
	})
}

func TestProductServicePriceHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_price_then_history_has_price_changed", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "PriceHistory"})
		require.NoError(t, err)

		err = application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 2000})
		require.NoError(t, err)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Contains(t, history, contract.ProductHistoryRow{Event: contract.EventProductPriceChanged, Price: 2000})
	})
}

func TestProductServiceQuantityHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_update_quantity_then_history_has_quantity_changed", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "QuantityHistory"})
		require.NoError(t, err)

		err = application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 75})
		require.NoError(t, err)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Contains(t, history, contract.ProductHistoryRow{Event: contract.EventProductQuantityChanged, Quantity: 75})
	})
}

func TestProductServiceFullHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_get_full_history_then_actions_in_order", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "FullHistory"})
		require.NoError(t, err)

		err = application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "FullHistoryUpdated"})
		require.NoError(t, err)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.GreaterOrEqual(t, len(history), 2)
		require.Equal(t, contract.EventProductCreated, history[0].Event)
		require.Equal(t, contract.EventProductUpdated, history[1].Event)
	})
}

func TestProductServiceBlockProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_block_product_then_blocked", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToBlock"})
		require.NoError(t, err)

		err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "Violates policy"})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusBlocked, product.Status)

		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Len(t, history, 2)
		require.Equal(t, contract.EventProductBlocked, history[1].Event)
		require.Equal(t, "Violates policy", history[1].Reason)
	})
}

func TestProductServiceBlockDeleted(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_block_deleted_product_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "BlockDeleted"})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})
		require.NoError(t, err)

		err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})

		require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
	})
}

func TestProductServiceDeleteWithReason(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_delete_with_reason_then_reason_in_history", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteReason"})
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
	})
}

func TestProductServiceDeleteBlocked(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "DeleteBlocked"})
		require.NoError(t, err)

		err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID})

		require.ErrorIs(t, err, contract.ErrProductBlocked)
	})
}

func TestProductServiceSearch(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_search_by_name_then_matching_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"})
		require.NoError(t, err)

		products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
	})
}

func TestProductServiceListByCategory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	catFilterID := uuid.NewString()
	otherCatID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{catFilterID, otherCatID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{catFilterID, otherCatID})
	})

	t.Run("when_list_by_category_then_matching_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: catFilterID, UserID: userID, Name: "CategoryFilter", Category: "Drinks"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherCatID, UserID: userID, Name: "OtherCategory", Category: "Food"})
		require.NoError(t, err)

		products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: catFilterID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
		require.NotContains(t, products, contract.Product{ID: otherCatID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Food"})
	})
}

func TestProductServiceListByPriceRange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	cheapID := uuid.NewString()
	expensiveID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{cheapID, expensiveID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{cheapID, expensiveID})
	})

	t.Run("when_list_by_price_range_then_filtered", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: cheapID, UserID: userID, Name: "Cheap", Price: 500})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: expensiveID, UserID: userID, Name: "Expensive", Price: 5000})
		require.NoError(t, err)

		products, err := application.ListProducts(ctx, contract.ListProducts{PriceFrom: 1000, PriceTo: 3000})

		require.NoError(t, err)
		require.NotContains(t, products, contract.Product{ID: cheapID, Name: "Cheap", UserID: userID, Status: contract.ProductStatusPending, Price: 500})
		require.NotContains(t, products, contract.Product{ID: expensiveID, Name: "Expensive", UserID: userID, Status: contract.ProductStatusPending, Price: 5000})
	})
}

func TestProductServiceListSortByPrice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	lowID := uuid.NewString()
	highID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{lowID, highID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{lowID, highID})
	})

	t.Run("when_sort_by_price_asc_then_products_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999})
		require.NoError(t, err)

		products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
		require.Contains(t, products, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})
	})
}

func TestProductServiceListSortByCreatedAt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	oldID := uuid.NewString()
	newID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{oldID, newID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{oldID, newID})
	})

	t.Run("when_sort_by_created_at_desc_then_products_returned", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: oldID, UserID: userID, Name: "OldProduct"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: newID, UserID: userID, Name: "NewProduct"})
		require.NoError(t, err)

		products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

		require.NoError(t, err)
		require.Contains(t, products, contract.Product{ID: oldID, Name: "OldProduct", UserID: userID, Status: contract.ProductStatusPending})
		require.Contains(t, products, contract.Product{ID: newID, Name: "NewProduct", UserID: userID, Status: contract.ProductStatusPending})
	})
}

func TestProductServiceModerationStatistics(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = ANY($1)`, []string{approvedID, rejectedID})
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = ANY($1)`, []string{approvedID, rejectedID})
	})

	t.Run("when_get_moderation_stats_then_counts", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
		require.NoError(t, err)

		err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
		require.NoError(t, err)

		approverID := uuid.NewString()
		err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: approverID})
		require.NoError(t, err)

		err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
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
			if m.ModeratorID == approverID {
				require.GreaterOrEqual(t, m.TotalApproved, uint64(1))
				found = true
			}
		}
		require.True(t, found)
	})
}

func TestProductServiceRequirePriceQuantity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	userID := uuid.NewString()

	t.Run("when_require_price_and_zero_price_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID:            uuid.NewString(),
			UserID:               userID,
			Name:                 "NoPrice",
			RequirePriceQuantity: true,
			Price:                0,
			Quantity:             100,
		})

		require.ErrorIs(t, err, contract.ErrProductPriceRequired)
	})

	t.Run("when_require_quantity_and_zero_quantity_then_error", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID:            uuid.NewString(),
			UserID:               userID,
			Name:                 "NoQuantity",
			RequirePriceQuantity: true,
			Price:                100,
			Quantity:             0,
		})

		require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
	})
}

func TestProductServiceUnblockProduct(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_unblock_product_then_not_blocked", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "ToUnblock"})
		require.NoError(t, err)

		err = application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: uuid.NewString()})
		require.NoError(t, err)

		err = application.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: uuid.NewString()})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
	})
}

func TestProductServiceAutoApprove(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	t.Run("when_create_cat_product_then_auto_approved", func(t *testing.T) {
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

	t.Run("when_product_history_then_rows", func(t *testing.T) {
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

func TestApplicationContractSmoke(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, app.DatabaseURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close(ctx))
	})

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `DELETE FROM event WHERE entry_id = $1`, productID)
		_, _ = conn.Exec(ctx, `DELETE FROM product WHERE id = $1`, productID)
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	t.Run("when_call_command_methods_then_no_error", func(t *testing.T) {
		require.NoError(t, application.UpdateProduct(ctx, contract.UpdateProduct{ProductID: productID, UserID: userID, Name: "Tea"}))
		require.NoError(t, application.UpdateProductPrice(ctx, contract.UpdateProductPrice{ProductID: productID, UserID: userID, Price: 100}))
		require.NoError(t, application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{ProductID: productID, UserID: userID, Quantity: 5}))
		require.NoError(t, application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: productID, ModeratorID: uuid.NewString()}))
		require.NoError(t, application.RejectProduct(ctx, contract.RejectProduct{ProductID: productID, ModeratorID: uuid.NewString(), Reason: "sufficiently long reason"}))
		require.NoError(t, application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: productID, UserID: userID}))
		require.NoError(t, application.RestoreProduct(ctx, contract.RestoreProduct{ProductID: productID, UserID: userID}))
		require.NoError(t, application.BlockProduct(ctx, contract.BlockProduct{ProductID: productID, ModeratorID: userID}))
		require.NoError(t, application.UnblockProduct(ctx, contract.UnblockProduct{ProductID: productID, ModeratorID: userID}))
	})

	t.Run("when_call_query_methods_then_no_error", func(t *testing.T) {
		_, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
		require.NoError(t, err)
		_, err = application.PendingProducts(ctx, contract.PendingProducts{})
		require.NoError(t, err)
		_, err = application.RejectedProducts(ctx, contract.RejectedProducts{})
		require.NoError(t, err)
		_, err = application.ListProducts(ctx, contract.ListProducts{})
		require.NoError(t, err)
		_, err = application.SearchProducts(ctx, contract.SearchProducts{Query: "x"})
		require.NoError(t, err)
		_, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
		require.NoError(t, err)
		_, err = application.ModerationStatistics(ctx, contract.ModerationStatistics{})
		require.NoError(t, err)
	})
}
