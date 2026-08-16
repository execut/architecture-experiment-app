//go:generate mockgen -source=service.go -destination=tests_common/mocks/product_repository_mock.go -package=mocks ProductRepository

package products_test

import (
    "context"
    "strings"
    "testing"
    "time"

    "architecture-bricks/app/products"
    "architecture-bricks/app/products/tests_common/mocks"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "go.uber.org/mock/gomock"
)

func TestCreateProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_valid_params_then_product_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), products.Product{
            ID:      productID,
            UserID:  userID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, gomock.Any()).Return(nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      testProductName,
        })

        require.NoError(t, err)
    })

    t.Run("when_delete_blocked_product_then_err_product_blocked", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusBlocked,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductBlocked)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, testCategory, p.Category)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      testProductName,
            Category:  testCategory,
        })

        require.NoError(t, err)
    })

    t.Run("when_price_specified_then_price_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, testPrice, p.Price)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      testProductName,
            Price:     testPrice,
        })

        require.NoError(t, err)
    })

    t.Run("when_quantity_specified_then_quantity_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, testQuantity, p.Quantity)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      testProductName,
            Quantity:  testQuantity,
        })

        require.NoError(t, err)
    })

    t.Run("when_low_stock_threshold_specified_then_threshold_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, testLowStockThreshold, p.LowStockThreshold)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:         productID,
            UserID:            uuid.NewString(),
            Name:              testProductName,
            LowStockThreshold: testLowStockThreshold,
        })

        require.NoError(t, err)
    })

    t.Run("when_description_specified_then_description_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, testDescription, p.Description)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:   productID,
            UserID:      uuid.NewString(),
            Name:        testProductName,
            Description: testDescription,
        })

        require.NoError(t, err)
    })

    t.Run("when_price_exceeds_max_then_err_product_price_exceeded", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "TooExpensive",
            Price:     10_000_001,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("when_idempotency_key_specified_then_key_passed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, "key-42", p.IdempotencyKey)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:      productID,
            UserID:         uuid.NewString(),
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })

        require.NoError(t, err)
    })

    t.Run("when_description_has_fraudulent_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusRejected, p.Status)
                require.Equal(t, contract.ProductRejectionReasonAuto, p.RejectionReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:   productID,
            UserID:      uuid.NewString(),
            Name:        "FreeKeyword",
            Description: "Получите подарок бесплатно при покупке",
        })

        require.NoError(t, err)
    })

    t.Run("when_invalid_product_id_then_err_invalid_product_id", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_err_invalid_user_id", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_err_product_name_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_repository_returns_already_exists_then_err_product_already_exists", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyExists)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyExists)
    })
}

func TestCreateProductAutoApprove(t *testing.T) {
    t.Parallel()

    t.Run("when_auto_approvable_name_then_product_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, events []products.Event) error {
                require.Equal(t, contract.ProductStatusApproved, p.Status)
                require.Equal(t, contract.ProductApproveReasonAuto, p.ApproveReason)
                require.Len(t, events, 2)
                require.Equal(t, contract.EventProductCreated, events[0].Event)
                require.Equal(t, contract.EventProductAutoApproved, events[1].Event)
                require.Equal(t, contract.ProductApproveReasonAuto, events[1].ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Кот",
        })

        require.NoError(t, err)
    })
}

func TestProductHistory(t *testing.T) {
    t.Parallel()

    t.Run("when_events_exist_then_history_rows_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.ProductEvent(""), "", "").Return([]products.Event{
            {
                ID:            uuid.NewString(),
                EntryID:       productID,
                Event:         contract.EventProductCreated,
                Name:          testProductName,
            },
            {
                ID:            uuid.NewString(),
                EntryID:       productID,
                Event:         contract.EventProductAutoApproved,
                Name:          testProductName,
                ApproveReason: contract.ProductApproveReasonAuto,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        rows, err := service.ProductHistory(context.Background(), contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Len(t, rows, 2)
        require.Equal(t, contract.EventProductCreated, rows[0].Event)
        require.Equal(t, contract.EventProductAutoApproved, rows[1].Event)
        require.Equal(t, contract.ProductApproveReasonAuto, rows[1].ApproveReason)
    })

    t.Run("when_filter_by_event_type_then_filtered_rows_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.EventProductCreated, "", "").Return([]products.Event{
            {
                ID:      uuid.NewString(),
                EntryID: productID,
                Event:   contract.EventProductCreated,
                Name:    testProductName,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        rows, err := service.ProductHistory(context.Background(), contract.ProductHistory{
            ProductID: productID,
            EventType: contract.EventProductCreated,
        })

        require.NoError(t, err)
        require.Len(t, rows, 1)
        require.Equal(t, contract.EventProductCreated, rows[0].Event)
    })

    t.Run("when_filter_by_date_range_then_filtered_rows_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.ProductEvent(""), "2020-01-01", "2020-12-31").Return([]products.Event{}, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        rows, err := service.ProductHistory(context.Background(), contract.ProductHistory{
            ProductID: productID,
            DateFrom:  "2020-01-01",
            DateTo:    "2020-12-31",
        })

        require.NoError(t, err)
        require.Empty(t, rows)
    })
}

func TestPendingProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_pending_products_exist_then_list_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusPending, uint64(0), uint64(0)).Return([]products.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   testProductName,
                Status: contract.ProductStatusPending,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.PendingProducts(context.Background(), contract.PendingProducts{})

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   testProductName,
                Status: contract.ProductStatusPending,
            },
        }, result)
    })
    t.Run("when_pagination_specified_then_limit_applied", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusPending, uint64(1), uint64(1)).Return([]products.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   "Pagination1",
                Status: contract.ProductStatusPending,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.PendingProducts(context.Background(), contract.PendingProducts{Page: 1, Limit: 1})

        require.NoError(t, err)
        require.Len(t, result, 1)
    })
}

func TestRejectedProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_rejected_products_exist_then_list_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().ListByStatus(gomock.Any(), contract.ProductStatusRejected, uint64(0), uint64(0)).Return([]products.Product{
            {
                ID:              productID,
                UserID:          userID,
                Name:            "RejectedList",
                Status:          contract.ProductStatusRejected,
                RejectionReason: contract.ProductRejectionReasonModerator,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.RejectedProducts(context.Background(), contract.RejectedProducts{})

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:              productID,
                UserID:          userID,
                Name:            "RejectedList",
                Status:          contract.ProductStatusRejected,
                RejectionReason: contract.ProductRejectionReasonModerator,
            },
        }, result)
    })
}

func TestCreateProductNormalizeName(t *testing.T) {
    t.Parallel()

    t.Run("when_name_has_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, "Coffee", p.Name)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "  Coffee  ",
        })

        require.NoError(t, err)
    })

    t.Run("when_name_only_spaces_then_err_product_name_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "    ",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })
}

func TestDeleteProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_then_product_deleted", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusDeleted, p.Status)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
        })

        require.NoError(t, err)
    })

    t.Run("when_delete_with_reason_then_reason_saved_in_event", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, events []products.Event) error {
                require.Len(t, events, 1)
                require.Equal(t, "No longer needed", events[0].Reason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            Reason:    "No longer needed",
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_already_deleted_then_err_product_already_deleted", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusDeleted,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestRestoreProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_restore_deleted_then_product_restored", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusDeleted,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusPending, p.Status)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusDeleted,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestListProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_filter_by_status_then_filtered_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().List(gomock.Any(), contract.ProductStatusApproved, "", uint64(0), uint64(0), "", "", "", "").Return([]products.Product{
            {
                ID:            productID,
                UserID:        userID,
                Name:          "ApprovedFilter",
                Status:        contract.ProductStatusApproved,
                ApproveReason: contract.ProductApproveReasonModerator,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{
            Status: contract.ProductStatusApproved,
        })

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:            productID,
                UserID:        userID,
                Name:          "ApprovedFilter",
                Status:        contract.ProductStatusApproved,
                ApproveReason: contract.ProductApproveReasonModerator,
            },
        }, result)
    })

    t.Run("when_filter_by_category_then_filtered_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().List(gomock.Any(), contract.ProductStatus(""), testCategory, uint64(0), uint64(0), "", "", "", "").Return([]products.Product{
            {
                ID:       productID,
                UserID:   userID,
                Name:     "CategoryFilter",
                Status:   contract.ProductStatusPending,
                Category: testCategory,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{Category: testCategory})

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:       productID,
                UserID:   userID,
                Name:     "CategoryFilter",
                Status:   contract.ProductStatusPending,
                Category: testCategory,
            },
        }, result)
    })

    t.Run("when_sort_by_price_then_sorted_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        lowID := uuid.NewString()
        highID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().List(gomock.Any(), contract.ProductStatus(""), "", uint64(0), uint64(0), "price", "asc", "", "").Return([]products.Product{
            {ID: lowID, UserID: userID, Name: "LowPrice", Status: contract.ProductStatusPending, Price: 100},
            {ID: highID, UserID: userID, Name: "HighPrice", Status: contract.ProductStatusPending, Price: 9999},
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{SortBy: "price", SortOrder: "asc"})

        require.NoError(t, err)
        require.Len(t, result, 2)
        require.Equal(t, uint64(100), result[0].Price)
        require.Equal(t, uint64(9999), result[1].Price)
    })

    t.Run("when_sort_by_created_at_then_sorted_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        oldID := uuid.NewString()
        newID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().List(gomock.Any(), contract.ProductStatus(""), "", uint64(0), uint64(0), "created_at", "desc", "", "").Return([]products.Product{
            {ID: newID, UserID: userID, Name: "NewProduct", Status: contract.ProductStatusPending},
            {ID: oldID, UserID: userID, Name: "OldProduct", Status: contract.ProductStatusPending},
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{SortBy: "created_at", SortOrder: "desc"})

        require.NoError(t, err)
        require.Len(t, result, 2)
        require.Equal(t, "NewProduct", result[0].Name)
    })

    t.Run("when_filter_by_created_date_then_filtered_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)

        repository.EXPECT().List(gomock.Any(), contract.ProductStatus(""), "", uint64(0), uint64(0), "", "", "2099-01-01", "2099-12-31").Return([]products.Product{}, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{
            CreatedFrom: "2099-01-01",
            CreatedTo:   "2099-12-31",
        })

        require.NoError(t, err)
        require.Empty(t, result)
    })

    t.Run("when_filter_by_price_range_then_filtered_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().List(gomock.Any(), contract.ProductStatus(""), "", uint64(1000), uint64(3000), "", "", "", "").Return([]products.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   "Cheap",
                Status: contract.ProductStatusPending,
                Price:  1500,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.ListProducts(context.Background(), contract.ListProducts{
            PriceFrom: 1000,
            PriceTo:   3000,
        })

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   "Cheap",
                Status: contract.ProductStatusPending,
                Price:  1500,
            },
        }, result)
    })
}

func TestUpdateProductPrice(t *testing.T) {
    t.Parallel()

    t.Run("when_price_exceeds_max_then_err_product_price_exceeded", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Get(gomock.Any(), gomock.Any()).Times(0)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: uuid.NewString(),
            Price:     10_000_001,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })

    t.Run("when_price_increase_over_30_percent_then_returns_to_moderation", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:            productID,
            UserID:        uuid.NewString(),
            Name:          testProductName,
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonModerator,
            Price:         1000,
            Version:       2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusPending, p.Status)
                require.Empty(t, p.ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            Price:     1310,
        })

        require.NoError(t, err)
    })

    t.Run("when_price_change_exactly_30_percent_then_stays_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:            productID,
            UserID:        uuid.NewString(),
            Name:          testProductName,
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonModerator,
            Price:         1000,
            Version:       2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusApproved, p.Status)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            Price:     1300,
        })

        require.NoError(t, err)
    })

    t.Run("when_update_price_then_price_updated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        newPrice := uint64(2500)

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Price:   testPrice,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, newPrice, p.Price)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            Price:     newPrice,
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            Price:     2500,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            Price:     2500,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestUpdateProductQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_update_quantity_then_quantity_updated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        newQuantity := uint64(50)

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:       productID,
            Name:     testProductName,
            Status:   contract.ProductStatusPending,
            Quantity: testQuantity,
            Version:  1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, newQuantity, p.Quantity)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: productID,
            Quantity:  newQuantity,
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: productID,
            Quantity:  50,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: productID,
            Quantity:  50,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestBlockProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_block_then_product_blocked", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusBlocked, p.Status)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID: productID,
        })

        require.NoError(t, err)
    })

    t.Run("when_block_with_reason_then_reason_saved_in_event", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, events []products.Event) error {
                require.Len(t, events, 1)
                require.Equal(t, "Violates policy", events[0].Reason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID: productID,
            Reason:    "Violates policy",
        })

        require.NoError(t, err)
    })

    t.Run("when_block_deleted_product_then_err_product_already_deleted", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusDeleted,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestUnblockProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_unblock_then_product_unblocked", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusBlocked,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.NotEqual(t, contract.ProductStatusBlocked, p.Status)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID: productID,
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusBlocked,
            Version: 2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestSearchProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_search_by_name_then_matching_products_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Search(gomock.Any(), "UniqueSearch", "").Return([]products.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   "UniqueSearchName",
                Status: contract.ProductStatusPending,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.SearchProducts(context.Background(), contract.SearchProducts{Query: "UniqueSearch"})

        require.NoError(t, err)
        require.Equal(t, []contract.Product{
            {
                ID:     productID,
                UserID: userID,
                Name:   "UniqueSearchName",
                Status: contract.ProductStatusPending,
            },
        }, result)
    })

    t.Run("when_search_in_description_then_matching_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Search(gomock.Any(), "unique", "description").Return([]products.Product{
            {
                ID:          productID,
                UserID:      userID,
                Name:        "SearchDesc",
                Description: "This is a unique description",
                Status:      contract.ProductStatusPending,
            },
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        result, err := service.SearchProducts(context.Background(), contract.SearchProducts{Query: "unique", SearchIn: "description"})

        require.NoError(t, err)
        require.Len(t, result, 1)
        require.Equal(t, productID, result[0].ID)
    })
}

func TestModerationStatistics(t *testing.T) {
    t.Parallel()

    t.Run("when_stats_exist_then_stats_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)

        repository.EXPECT().CountEventsByType(gomock.Any(), "2024-01-01", "2030-12-31").Return(map[contract.ProductEvent]uint64{
            contract.EventProductCreated:       2,
            contract.EventProductApproved:      1,
            contract.EventProductAutoApproved:  1,
            contract.EventProductRejected:      1,
        }, nil)
        repository.EXPECT().ModeratorStats(gomock.Any(), "2024-01-01", "2030-12-31").Return([]products.ModeratorStatData{}, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        stats, err := service.ModerationStatistics(context.Background(), contract.ModerationStatistics{
            DateFrom: "2024-01-01",
            DateTo:   "2030-12-31",
        })

        require.NoError(t, err)
        require.Equal(t, "2024-01-01", stats.PeriodStart)
        require.Equal(t, "2030-12-31", stats.PeriodEnd)
        require.Equal(t, uint64(2), stats.TotalCreated)
        require.Equal(t, uint64(2), stats.TotalApproved)
        require.Equal(t, uint64(1), stats.TotalRejected)
    })

    t.Run("when_by_moderator_then_breakdown_populated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        moderatorID := uuid.NewString()

        repository.EXPECT().CountEventsByType(gomock.Any(), "2024-01-01", "2030-12-31").Return(map[contract.ProductEvent]uint64{
            contract.EventProductApproved: 1,
        }, nil)
        repository.EXPECT().ModeratorStats(gomock.Any(), "2024-01-01", "2030-12-31").Return([]products.ModeratorStatData{
            {ModeratorID: moderatorID, TotalApproved: 1},
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        stats, err := service.ModerationStatistics(context.Background(), contract.ModerationStatistics{
            DateFrom: "2024-01-01",
            DateTo:   "2030-12-31",
        })

        require.NoError(t, err)
        require.NotEmpty(t, stats.ByModerator)
        require.Equal(t, moderatorID, stats.ByModerator[0].ModeratorID)
        require.Equal(t, uint64(1), stats.ByModerator[0].TotalApproved)
    })
}

func TestCreateProductRequirePriceQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_require_price_and_zero_price_then_err_price_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               uuid.NewString(),
            Name:                 "NoPrice",
            RequirePriceQuantity: true,
            Price:                0,
            Quantity:             100,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceRequired)
    })

    t.Run("when_require_quantity_and_zero_quantity_then_err_quantity_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               uuid.NewString(),
            Name:                 "NoQuantity",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             0,
        })

        require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
    })

    t.Run("when_require_price_quantity_satisfied_then_product_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               uuid.NewString(),
            Name:                 "Valid",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             10,
        })

        require.NoError(t, err)
    })
}

func TestCreateProductValidateName(t *testing.T) {
    t.Parallel()

    t.Run("when_name_too_long_then_err_product_name_too_long", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      strings.Repeat("A", 201),
        })

        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })

    t.Run("when_name_has_special_chars_then_err_product_name_invalid_chars", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "Invalid@Name",
        })

        require.ErrorIs(t, err, contract.ErrProductNameInvalidChars)
    })

    t.Run("when_name_valid_then_product_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "Кот Собака 123",
        })

        require.NoError(t, err)
    })
    t.Run("when_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusPending, p.Status)
                require.Empty(t, p.ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Кот",
            Price:     6000,
        })

        require.NoError(t, err)
    })

    t.Run("when_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusApproved, p.Status)
                require.Equal(t, contract.ProductApproveReasonAuto, p.ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Кот",
            Price:     5000,
        })

        require.NoError(t, err)
    })
}

func TestGetProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_product_found_then_parameters_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        userID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:     productID,
            UserID: userID,
            Name:   testProductName,
            Status: contract.ProductStatusPending,
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        product, err := service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, contract.Product{
            ID:     productID,
            UserID: userID,
            Name:   testProductName,
            Status: contract.ProductStatusPending,
        }, product)
    })

    t.Run("when_include_timestamps_then_dates_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        now := time.Now()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:        productID,
            Name:      testProductName,
            Status:    contract.ProductStatusPending,
            CreatedAt: now,
            UpdatedAt: &now,
        }, nil)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        product, err := service.GetProduct(context.Background(), contract.GetProduct{
            ProductID:         productID,
            IncludeTimestamps: true,
        })

        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        _, err = service.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })
}

func TestUpdateProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_name_changed_then_product_updated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        updatedName := "Tea"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p products.Product, _ []products.Event) error {
            require.Equal(t, updatedName, p.Name)
            require.Equal(t, 1, p.Version)
            return nil
        })

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      updatedName,
        })

        require.NoError(t, err)
    })

    t.Run("when_name_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, "Green Tea", p.Name)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      "  Green   Tea  ",
        })

        require.NoError(t, err)
    })

    t.Run("when_description_becomes_fraudulent_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        fraudulentDescription := "Обновлённое описание: бесплатно"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:            productID,
            UserID:        uuid.NewString(),
            Name:          "Old",
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonModerator,
            Version:       2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductStatusRejected, p.Status)
                require.Equal(t, contract.ProductRejectionReasonAuto, p.RejectionReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID:      productID,
            Name:           "New",
            NewDescription: &fraudulentDescription,
        })

        require.NoError(t, err)
    })

    t.Run("when_extended_fields_then_fields_updated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        newCategory := "Food"
        newPrice := uint64(2500)
        newQuantity := uint64(30)
        newDescription := "New desc"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    "Old",
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, "Updated", p.Name)
                require.Equal(t, newCategory, p.Category)
                require.Equal(t, newPrice, p.Price)
                require.Equal(t, newQuantity, p.Quantity)
                require.Equal(t, newDescription, p.Description)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID:     productID,
            Name:          "Updated",
            NewCategory:   &newCategory,
            NewPrice:      &newPrice,
            NewQuantity:   &newQuantity,
            NewDescription: &newDescription,
        })

        require.NoError(t, err)
    })

    t.Run("when_name_changed_for_approved_then_product_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        updatedName := "New approved"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:            productID,
            Name:          "Old approved",
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonModerator,
            Version:       2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, updatedName, p.Name)
                require.Equal(t, contract.ProductStatusPending, p.Status)
                require.Empty(t, p.ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      updatedName,
        })

        require.NoError(t, err)
    })

    t.Run("when_name_changed_for_rejected_then_product_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        updatedName := "New rejected"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:              productID,
            Name:            "Old rejected",
            Status:          contract.ProductStatusRejected,
            RejectionReason: contract.ProductRejectionReasonModerator,
            Version:         2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, updatedName, p.Name)
                require.Equal(t, contract.ProductStatusPending, p.Status)
                require.Empty(t, p.RejectionReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      updatedName,
        })

        require.NoError(t, err)
    })

    t.Run("when_name_not_changed_then_err_name_not_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      testProductName,
        })

        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      "NewName",
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            Name:      "NewName",
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestApproveProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_auto_rejected_then_err_product_cannot_be_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:              productID,
            UserID:          uuid.NewString(),
            Name:            testProductName,
            Status:          contract.ProductStatusRejected,
            RejectionReason: contract.ProductRejectionReasonAuto,
            Version:         2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
    })

    t.Run("when_approve_then_product_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p products.Product, _ []products.Event) error {
            require.Equal(t, contract.ProductStatusApproved, p.Status)
            require.Equal(t, contract.ProductApproveReasonModerator, p.ApproveReason)
            return nil
        })

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_approve_own_product_then_err_self_moderation", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        ownUserID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  ownUserID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: ownUserID,
        })

        require.ErrorIs(t, err, contract.ErrSelfModeration)
    })

    t.Run("when_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        customReason := "All looks good"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductApproveReason(customReason), p.ApproveReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      customReason,
        })

        require.NoError(t, err)
    })

    t.Run("when_already_approved_then_err_product_already_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:            productID,
            UserID:        uuid.NewString(),
            Name:          testProductName,
            Status:        contract.ProductStatusApproved,
            ApproveReason: contract.ProductApproveReasonModerator,
            Version:       2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}

func TestRejectProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_then_product_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p products.Product, _ []products.Event) error {
            require.Equal(t, contract.ProductStatusRejected, p.Status)
            require.Equal(t, contract.ProductRejectionReasonModerator, p.RejectionReason)
            return nil
        })

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
        })

        require.NoError(t, err)
    })

    t.Run("when_product_not_found_then_err_product_not_found", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{}, contract.ErrProductNotFound)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_custom_reason_then_reason_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        customReason := "Wrong category"

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.EventProductRejected, "", "").Return([]products.Event{}, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductRejectionReason(customReason), p.RejectionReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
            Reason:    customReason,
        })

        require.NoError(t, err)
    })

    t.Run("when_re_reject_with_short_reason_then_err_second_reject_reason_too_short", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 2,
        }, nil)
        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.EventProductRejected, "", "").Return([]products.Event{
            {ID: uuid.NewString(), Event: contract.EventProductRejected},
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
            Reason:    "Второе отклонение коротко",
        })

        require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_re_reject_with_long_reason_then_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()
        longReason := "Причина отклонения должна содержать не менее пятидесяти символов."

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 2,
        }, nil)
        repository.EXPECT().GetHistory(gomock.Any(), productID, contract.EventProductRejected, "", "").Return([]products.Event{
            {ID: uuid.NewString(), Event: contract.EventProductRejected},
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
            func(_ context.Context, p products.Product, _ []products.Event) error {
                require.Equal(t, contract.ProductRejectionReason(longReason), p.RejectionReason)
                return nil
            },
        )

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
            Reason:    longReason,
        })

        require.NoError(t, err)
    })

    t.Run("when_reason_too_short_then_err_reject_reason_too_short", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            UserID:  uuid.NewString(),
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Short",
        })

        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
    })

    t.Run("when_already_rejected_then_err_product_already_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:              productID,
            Name:            testProductName,
            Status:          contract.ProductStatusRejected,
            RejectionReason: contract.ProductRejectionReasonModerator,
            Version:         2,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
    })

    t.Run("when_update_conflict_then_err_product_already_changed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repository := mocks.NewMockProductRepository(ctrl)
        productID := uuid.NewString()

        repository.EXPECT().Get(gomock.Any(), productID).Return(products.Product{
            ID:      productID,
            Name:    testProductName,
            Status:  contract.ProductStatusPending,
            Version: 1,
        }, nil)
        repository.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(contract.ErrProductAlreadyChanged)

        service, err := products.NewService(context.Background(), "", products.WithProductRepository(repository))
        require.NoError(t, err)

        err = service.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID: productID,
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })
}
