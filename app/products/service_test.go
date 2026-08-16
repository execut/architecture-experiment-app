package products_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"architecture-bricks/app"
	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

const databaseURL = "postgres://postgres@localhost:15433/products?sslmode=disable"

// TestServiceLifecycle — обязательный integration-live-тест жизненного цикла через контракт.
func TestServiceLifecycle(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	t.Run("create", func(t *testing.T) {
		err := application.CreateProduct(ctx, contract.CreateProduct{
			ProductID:         productID,
			UserID:            userID,
			Name:              "Coffee",
			Category:          "Drinks",
			Price:             1500,
			Quantity:          10,
			LowStockThreshold: 5,
			Description:       "Fresh beans",
		})

		require.NoError(t, err)
	})

	t.Run("get", func(t *testing.T) {
		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:                productID,
			Name:              "Coffee",
			UserID:            userID,
			Category:          "Drinks",
			Description:       "Fresh beans",
			Price:             1500,
			Quantity:          10,
			LowStockThreshold: 5,
			Status:            contract.ProductStatusPending,
		}, product)
	})

	t.Run("update_name", func(t *testing.T) {
		newCategory := "Food"
		newPrice := uint64(2500)
		err := application.UpdateProduct(ctx, contract.UpdateProduct{
			ProductID:   productID,
			UserID:      userID,
			Name:        "Tea",
			NewCategory: &newCategory,
			NewPrice:    &newPrice,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.Product{
			ID:                productID,
			Name:              "Tea",
			UserID:            userID,
			Category:          "Food",
			Description:       "Fresh beans",
			Price:             2500,
			Quantity:          10,
			LowStockThreshold: 5,
			Status:            contract.ProductStatusPending,
		}, product)
	})

	t.Run("update_price", func(t *testing.T) {
		err := application.UpdateProductPrice(ctx, contract.UpdateProductPrice{
			ProductID: productID,
			UserID:    userID,
			Price:     2500,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(2500), product.Price)
	})

	t.Run("update_quantity", func(t *testing.T) {
		err := application.UpdateProductQuantity(ctx, contract.UpdateProductQuantity{
			ProductID: productID,
			UserID:    userID,
			Quantity:  50,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, uint64(50), product.Quantity)
	})

	t.Run("approve", func(t *testing.T) {
		err := application.ApproveProduct(ctx, contract.ApproveProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
			Reason:      "Looks good",
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusApproved, product.Status)
		require.Equal(t, contract.ProductApproveReason("Looks good"), product.ApproveReason)
	})

	t.Run("reject", func(t *testing.T) {
		err := application.RejectProduct(ctx, contract.RejectProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
			Reason:      "Wrong category",
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusRejected, product.Status)
		require.Equal(t, contract.ProductRejectionReason("Wrong category"), product.RejectionReason)
	})

	t.Run("history", func(t *testing.T) {
		history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})

		require.NoError(t, err)
		require.Len(t, history, 6)
		for i := range history {
			if history[i].Event != contract.EventProductPriceChanged && history[i].Event != contract.EventProductQuantityChanged {
				require.NotEmpty(t, history[i].ID)
			}
			history[i].ID = ""
			history[i].ModeratorID = ""
		}
		require.Equal(t, []contract.ProductHistoryRow{
			{Event: contract.EventProductCreated, Name: "Coffee"},
			{Event: contract.EventProductUpdated, Name: "Tea"},
			{Event: contract.EventProductPriceChanged, Price: 2500},
			{Event: contract.EventProductQuantityChanged, Quantity: 50},
			{Event: contract.EventProductApproved, Name: "Tea", ApproveReason: contract.ProductApproveReason("Looks good")},
			{Event: contract.EventProductRejected, Name: "Tea", RejectionReason: contract.ProductRejectionReason("Wrong category")},
		}, history)
	})

	t.Run("block", func(t *testing.T) {
		err := application.BlockProduct(ctx, contract.BlockProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
			Reason:      "Violates policy",
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusBlocked, product.Status)
	})

	t.Run("unblock", func(t *testing.T) {
		err := application.UnblockProduct(ctx, contract.UnblockProduct{
			ProductID:   productID,
			ModeratorID: uuid.NewString(),
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.NotEqual(t, contract.ProductStatusBlocked, product.Status)
	})

	t.Run("delete", func(t *testing.T) {
		err := application.DeleteProduct(ctx, contract.DeleteProduct{
			ProductID: productID,
			UserID:    userID,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusDeleted, product.Status)
	})

	t.Run("restore", func(t *testing.T) {
		err := application.RestoreProduct(ctx, contract.RestoreProduct{
			ProductID: productID,
			UserID:    userID,
		})

		require.NoError(t, err)

		product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})

		require.NoError(t, err)
		require.Equal(t, contract.ProductStatusPending, product.Status)
	})
}

func TestCreateProduct_when_already_exists_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})

	require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
}

func TestGetProduct_when_not_found_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	_, err = application.GetProduct(ctx, contract.GetProduct{ProductID: uuid.NewString()})

	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProduct_when_not_found_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	err = application.UpdateProduct(ctx, contract.UpdateProduct{
		ProductID: uuid.NewString(),
		UserID:    uuid.NewString(),
		Name:      "NewName",
	})

	require.ErrorIs(t, err, contract.ErrProductNotFound)
}

func TestUpdateProduct_when_conflict_then_storage_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Coffee",
	})
	require.NoError(t, err)

	const goroutines = 5
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	conflictCount := 0

	for i := range goroutines {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			err := application.UpdateProduct(ctx, contract.UpdateProduct{
				ProductID: productID,
				UserID:    userID,
				Name:      fmt.Sprintf("Name-%d", idx),
			})

			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				successCount++
			case errors.Is(err, contract.ErrProductAlreadyChanged):
				conflictCount++
			default:
				t.Error(err)
			}
		}(i)
	}

	wg.Wait()

	require.GreaterOrEqual(t, successCount, 1)
	require.GreaterOrEqual(t, conflictCount, 1)
}

func TestCreateProduct_when_auto_approvable_then_approved_with_history(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM event WHERE entry_id = $1`, productID)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{
		ProductID: productID,
		UserID:    userID,
		Name:      "Кот",
	})
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: productID})
	require.NoError(t, err)
	require.Equal(t, contract.ProductStatusApproved, product.Status)
	require.Equal(t, contract.ProductApproveReasonAuto, product.ApproveReason)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: productID})
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
	require.Equal(t, "Кот", history[0].Name)
	require.Equal(t, contract.EventProductAutoApproved, history[1].Event)
	require.Equal(t, "Кот", history[1].Name)
	require.Equal(t, contract.ProductApproveReasonAuto, history[1].ApproveReason)
}

func TestProductHistory_when_invalid_id_then_error(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	_, err = application.ProductHistory(ctx, contract.ProductHistory{ProductID: "not-a-uuid"})

	require.ErrorIs(t, err, contract.ErrInvalidProductID)
}

func TestPendingProducts_when_returns_only_pending(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{pendingID, approvedID, rejectedID})
		pool.Close()
	})

	for _, p := range []struct {
		id   string
		name string
	}{
		{pendingID, "Pending"},
		{approvedID, "Approved list"},
		{rejectedID, "Rejected list"},
	} {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: p.id, UserID: userID, Name: p.name})
		require.NoError(t, err)
	}

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	products, err := application.PendingProducts(ctx, contract.PendingProducts{})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: pendingID, Name: "Pending", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "Approved list", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, products, contract.Product{ID: rejectedID, Name: "Rejected list", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
}

func TestRejectedProducts_when_returns_only_rejected(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	rejectedID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{rejectedID, approvedID})
		pool.Close()
	})

	for _, p := range []struct {
		id   string
		name string
	}{
		{rejectedID, "RejectedList"},
		{approvedID, "ApprovedList"},
	} {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: p.id, UserID: userID, Name: p.name})
		require.NoError(t, err)
	}

	err = application.RejectProduct(ctx, contract.RejectProduct{ProductID: rejectedID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	products, err := application.RejectedProducts(ctx, contract.RejectedProducts{})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: rejectedID, Name: "RejectedList", UserID: userID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator})
	require.NotContains(t, products, contract.Product{ID: approvedID, Name: "ApprovedList", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
}

func TestListProducts_when_filter_by_status_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pendingID := uuid.NewString()
	approvedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{pendingID, approvedID})
		pool.Close()
	})

	for _, p := range []struct {
		id   string
		name string
	}{
		{pendingID, "PendingFilter"},
		{approvedID, "ApprovedFilter"},
	} {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: p.id, UserID: userID, Name: p.name})
		require.NoError(t, err)
	}

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
	require.NoError(t, err)

	pending, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusPending})
	require.NoError(t, err)
	require.Contains(t, pending, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
	require.NotContains(t, pending, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})

	approved, err := application.ListProducts(ctx, contract.ListProducts{Status: contract.ProductStatusApproved})
	require.NoError(t, err)
	require.Contains(t, approved, contract.Product{ID: approvedID, Name: "ApprovedFilter", UserID: userID, Status: contract.ProductStatusApproved, ApproveReason: contract.ProductApproveReasonModerator})
	require.NotContains(t, approved, contract.Product{ID: pendingID, Name: "PendingFilter", UserID: userID, Status: contract.ProductStatusPending})
}

func TestSearchProducts_when_search_by_name_then_matching_returned(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	productID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, productID)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: productID, UserID: userID, Name: "UniqueSearchName"})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "UniqueSearch"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: productID, Name: "UniqueSearchName", UserID: userID, Status: contract.ProductStatusPending})
}

func TestListProducts_when_filter_by_category_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	catID := uuid.NewString()
	otherID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{catID, otherID})
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: catID, UserID: userID, Name: "CategoryFilter", Category: "Drinks"})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherID, UserID: userID, Name: "OtherCategory", Category: "Snacks"})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{Category: "Drinks"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: catID, Name: "CategoryFilter", UserID: userID, Status: contract.ProductStatusPending, Category: "Drinks"})
	require.NotContains(t, products, contract.Product{ID: otherID, Name: "OtherCategory", UserID: userID, Status: contract.ProductStatusPending, Category: "Snacks"})
}

func TestListProducts_when_filter_by_price_range_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	cheapID := uuid.NewString()
	expensiveID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{cheapID, expensiveID})
		pool.Close()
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

func TestListProducts_when_sort_by_price_then_sorted(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	lowID := uuid.NewString()
	highID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{lowID, highID})
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: highID, UserID: userID, Name: "HighPrice", Price: 9999})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: lowID, UserID: userID, Name: "LowPrice", Price: 100})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{SortBy: "price", SortOrder: "asc"})
	require.NoError(t, err)

	require.Contains(t, products, contract.Product{ID: lowID, Name: "LowPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 100})
	require.Contains(t, products, contract.Product{ID: highID, Name: "HighPrice", UserID: userID, Status: contract.ProductStatusPending, Price: 9999})

	var lowIndex, highIndex int = -1, -1
	for i, p := range products {
		if p.ID == lowID {
			lowIndex = i
		}
		if p.ID == highID {
			highIndex = i
		}
	}
	require.Equal(t, true, lowIndex >= 0 && highIndex >= 0 && lowIndex < highIndex)
}

func TestModerationStatistics_then_counts_returned(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	approvedID := uuid.NewString()
	rejectedID := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{approvedID, rejectedID})
		_, _ = pool.Exec(context.Background(), `DELETE FROM event WHERE entry_id = ANY($1::uuid[])`,
			[]string{approvedID, rejectedID})
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: approvedID, UserID: userID, Name: "StatsApproved"})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: rejectedID, UserID: userID, Name: "StatsRejected"})
	require.NoError(t, err)

	err = application.ApproveProduct(ctx, contract.ApproveProduct{ProductID: approvedID, ModeratorID: uuid.NewString()})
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
}

func TestPendingProducts_when_paginated_then_limit_applied(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid1 := uuid.NewString()
	pid2 := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{pid1, pid2})
		pool.Close()
	})

	for _, p := range []string{pid1, pid2} {
		err := application.CreateProduct(ctx, contract.CreateProduct{ProductID: p, UserID: userID, Name: "Paginated"})
		require.NoError(t, err)
	}

	products, err := application.PendingProducts(ctx, contract.PendingProducts{Page: 1, Limit: 1})
	require.NoError(t, err)

	require.Len(t, products, 1)
}

func TestListProducts_when_filter_by_created_date_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, pid)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateFilter"})
	require.NoError(t, err)

	products, err := application.ListProducts(ctx, contract.ListProducts{CreatedFrom: "2099-01-01", CreatedTo: "2099-12-31"})
	require.NoError(t, err)

	require.Empty(t, products)
}

func TestSearchProducts_when_search_in_description_then_matching_returned(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	otherPid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = ANY($1::uuid[])`,
			[]string{pid, otherPid})
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "SearchDesc", Description: "This is a unique description"})
	require.NoError(t, err)

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: otherPid, UserID: userID, Name: "OtherProduct", Description: "Some other description"})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "unique", SearchIn: "description"})
	require.NoError(t, err)

	require.Len(t, products, 1)
	require.Equal(t, pid, products[0].ID)
}

func TestSearchProducts_when_case_insensitive_then_matching_returned(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, pid)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "CaseSensitive"})
	require.NoError(t, err)

	products, err := application.SearchProducts(ctx, contract.SearchProducts{Query: "casesensitive"})
	require.NoError(t, err)

	require.Len(t, products, 1)
	require.Equal(t, pid, products[0].ID)
}

func TestProductHistory_when_filter_by_event_type_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, pid)
		_, _ = pool.Exec(context.Background(), `DELETE FROM event WHERE entry_id = $1`, pid)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "EventFilter"})
	require.NoError(t, err)

	err = application.DeleteProduct(ctx, contract.DeleteProduct{ProductID: pid, UserID: userID})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: pid, EventType: contract.EventProductCreated})
	require.NoError(t, err)

	require.Len(t, history, 1)
	require.Equal(t, contract.EventProductCreated, history[0].Event)
}

func TestProductHistory_when_filter_by_date_range_then_filtered(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, pid)
		_, _ = pool.Exec(context.Background(), `DELETE FROM event WHERE entry_id = $1`, pid)
		pool.Close()
	})

	err = application.CreateProduct(ctx, contract.CreateProduct{ProductID: pid, UserID: userID, Name: "DateRange"})
	require.NoError(t, err)

	history, err := application.ProductHistory(ctx, contract.ProductHistory{ProductID: pid, DateFrom: "2020-01-01", DateTo: "2020-12-31"})
	require.NoError(t, err)

	require.Empty(t, history)
}

func TestCreateProduct_when_idempotency_key_reused_then_no_duplicate(t *testing.T) {
	ctx := context.Background()

	application, err := app.NewApplication(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	pid := uuid.NewString()
	userID := uuid.NewString()

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product WHERE id = $1`, pid)
		pool.Close()
	})

	params := contract.CreateProduct{ProductID: pid, UserID: userID, Name: "Idempotent", IdempotencyKey: uuid.NewString()}

	err = application.CreateProduct(ctx, params)
	require.NoError(t, err)

	err = application.CreateProduct(ctx, params)
	require.NoError(t, err)

	product, err := application.GetProduct(ctx, contract.GetProduct{ProductID: pid})
	require.NoError(t, err)
	require.Equal(t, "Idempotent", product.Name)
}
