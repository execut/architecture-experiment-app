package products

import (
    "context"
    "testing"

    "architecture-bricks/app/products/mocks"
    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "go.uber.org/mock/gomock"
)

func TestService_CreateProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_empty_name_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_valid_params_then_product_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        productID := uuid.NewString()
        userID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.NoError(t, err)
    })

    t.Run("when_create_cat_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        productID := uuid.NewString()
        userID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)
        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonAuto).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Кот",
        })

        require.NoError(t, err)
    })

    t.Run("when_create_dog_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        productID := uuid.NewString()
        userID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)
        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonAuto).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Собака",
        })

        require.NoError(t, err)
    })
}

func TestService_GetProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        _, err := s.GetProduct(context.Background(), contract.GetProduct{ProductID: "not-a-uuid"})

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Get(gomock.Any(), productID, false).Return(contract.Product{}, contract.ErrProductNotFound)

        _, err := s.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_product_found_then_parameters_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()
        userID := uuid.NewString()

        expected := contract.Product{
            ID:     productID,
            Name:   "Coffee",
            UserID: userID,
            Status: contract.ProductStatusPending,
        }
        repo.EXPECT().Get(gomock.Any(), productID, false).Return(expected, nil)

        product, err := s.GetProduct(context.Background(), contract.GetProduct{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, expected, product)
    })
}

func TestService_UpdateProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Name:      "Tea",
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
            Name:      "Tea",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Tea",
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_name_not_changed_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Coffee"}, 1, nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Coffee",
        })

        require.ErrorIs(t, err, contract.ErrProductNameNotChanged)
    })

    t.Run("when_update_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Coffee", Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Update(gomock.Any(), productID, 1, contract.ProductUpdate{Name: "Tea", NewStatus: contract.ProductStatusPending}).
            Return(contract.ErrProductAlreadyChanged)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Tea",
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_name_changed_then_updated", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Coffee", Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Update(gomock.Any(), productID, 1, contract.ProductUpdate{Name: "Tea", NewStatus: contract.ProductStatusPending}).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Tea",
        })

        require.NoError(t, err)
    })

    t.Run("when_update_approved_product_name_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Old", Status: contract.ProductStatusApproved}, 2, nil)
        repo.EXPECT().Update(gomock.Any(), productID, 2, contract.ProductUpdate{Name: "New", NewStatus: contract.ProductStatusPending}).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "New",
        })

        require.NoError(t, err)
    })

    t.Run("when_update_rejected_product_name_then_returns_to_pending", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Old", Status: contract.ProductStatusRejected}, 2, nil)
        repo.EXPECT().Update(gomock.Any(), productID, 2, contract.ProductUpdate{Name: "New", NewStatus: contract.ProductStatusPending}).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "New",
        })

        require.NoError(t, err)
    })
}

func TestService_ApproveProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   "not-a-uuid",
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_moderator_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: "not-a-uuid",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_already_approved_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusApproved}, 2, nil)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyApproved)
    })

    t.Run("when_approve_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonModerator).Return(contract.ErrProductAlreadyChanged)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_approved_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonModerator).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)
    })

    t.Run("when_approve_with_custom_reason_then_custom_reason_used", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReason("All looks good")).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "All looks good",
        })

        require.NoError(t, err)
    })
}

func TestService_RejectProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   "not-a-uuid",
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_moderator_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   uuid.NewString(),
            ModeratorID: "not-a-uuid",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_already_rejected_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusRejected}, 2, nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyRejected)
    })

    t.Run("when_reject_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReasonModerator).Return(contract.ErrProductAlreadyChanged)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_rejected_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReasonModerator).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)
    })

    t.Run("when_reject_with_custom_reason_then_custom_reason_used", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().WasPreviouslyRejected(gomock.Any(), productID).Return(false, nil)
        repo.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReason("Wrong category")).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Wrong category",
        })

        require.NoError(t, err)
    })
}


func TestService_ProductHistory(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        _, err := s.ProductHistory(context.Background(), contract.ProductHistory{ProductID: "not-a-uuid"})

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_history_then_rows_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        expected := []contract.ProductHistoryRow{
            {ID: uuid.NewString(), Event: contract.EventProductCreated, Name: "Кот"},
            {ID: uuid.NewString(), Event: contract.EventProductAutoApproved, Name: "Кот", ApproveReason: contract.ProductApproveReasonAuto},
        }
        repo.EXPECT().History(gomock.Any(), productID, contract.ProductEvent(""), "", "").Return(expected, nil)

        history, err := s.ProductHistory(context.Background(), contract.ProductHistory{ProductID: productID})

        require.NoError(t, err)
        require.Equal(t, expected, history)
    })
}

func TestService_PendingProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_pending_products_then_list_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        expected := []contract.Product{
            {ID: uuid.NewString(), Name: "Pending", UserID: uuid.NewString(), Status: contract.ProductStatusPending},
        }
        repo.EXPECT().Pending(gomock.Any(), uint64(0), uint64(0)).Return(expected, nil)

        products, err := s.PendingProducts(context.Background(), contract.PendingProducts{})

        require.NoError(t, err)
        require.Equal(t, expected, products)
    })

    t.Run("when_pending_products_empty_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        repo.EXPECT().Pending(gomock.Any(), uint64(0), uint64(0)).Return([]contract.Product{}, nil)

        products, err := s.PendingProducts(context.Background(), contract.PendingProducts{})

        require.NoError(t, err)
        require.Empty(t, products)
    })
}

func TestService_ProductNameNormalization(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        var created contract.Product
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p contract.Product) error {
            created = p
            return nil
        })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "  Coffee  ",
        })

        require.NoError(t, err)
        require.Equal(t, "Coffee", created.Name)
    })

    t.Run("when_create_with_only_spaces_then_name_required", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "     ",
        })

        require.ErrorIs(t, err, contract.ErrProductNameRequired)
    })

    t.Run("when_update_with_extra_spaces_then_name_normalized", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "Coffee", Status: contract.ProductStatusPending}, 1, nil)

        var updatedName string
        repo.EXPECT().Update(gomock.Any(), productID, 1, gomock.Any()).
            DoAndReturn(func(_ context.Context, _ string, _ int, upd contract.ProductUpdate) error {
                updatedName = upd.Name
                return nil
            })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "  Green   Tea  ",
        })

        require.NoError(t, err)
        require.Equal(t, "Green Tea", updatedName)
    })
}

func TestService_DeleteProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_already_deleted_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusDeleted}, 1, nil)

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyDeleted)
    })

    t.Run("when_delete_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Delete(gomock.Any(), productID, 1).Return(contract.ErrProductAlreadyChanged)

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_deleted_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Delete(gomock.Any(), productID, 1).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.NoError(t, err)
    })
}

func TestService_RestoreProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_invalid_user_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: uuid.NewString(),
            UserID:    "not-a-uuid",
        })

        require.ErrorIs(t, err, contract.ErrInvalidUserID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_product_not_deleted_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotDeleted)
    })

    t.Run("when_restore_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusDeleted}, 1, nil)
        repo.EXPECT().Restore(gomock.Any(), productID, 1).Return(contract.ErrProductAlreadyChanged)

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_restored_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusDeleted}, 1, nil)
        repo.EXPECT().Restore(gomock.Any(), productID, 1).Return(nil)

        err := s.RestoreProduct(context.Background(), contract.RestoreProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.NoError(t, err)
    })
}

func TestService_RejectedProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_rejected_products_then_list_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        expected := []contract.Product{
            {ID: uuid.NewString(), Name: "RejectedList", UserID: uuid.NewString(), Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonModerator},
        }
        repo.EXPECT().Rejected(gomock.Any()).Return(expected, nil)

        products, err := s.RejectedProducts(context.Background(), contract.RejectedProducts{})

        require.NoError(t, err)
        require.Equal(t, expected, products)
    })
}

func TestService_ListProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_list_products_then_list_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        params := contract.ListProducts{Status: contract.ProductStatusPending}
        expected := []contract.Product{
            {ID: uuid.NewString(), Name: "PendingFilter", UserID: uuid.NewString(), Status: contract.ProductStatusPending},
        }
        repo.EXPECT().List(gomock.Any(), params).Return(expected, nil)

        products, err := s.ListProducts(context.Background(), params)

        require.NoError(t, err)
        require.Equal(t, expected, products)
    })
}

func TestService_CreateProduct_Category(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_category_then_category_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        var created contract.Product
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p contract.Product) error {
            created = p
            return nil
        })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Categorized",
            Category:  "Drinks",
        })

        require.NoError(t, err)
        require.Equal(t, "Drinks", created.Category)
    })
}

func TestService_CreateProduct_Price(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_price_then_price_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        var created contract.Product
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p contract.Product) error {
            created = p
            return nil
        })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Priced",
            Price:     1500,
        })

        require.NoError(t, err)
        require.Equal(t, uint64(1500), created.Price)
    })
}

func TestService_CreateProduct_Quantity(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_quantity_then_quantity_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        var created contract.Product
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p contract.Product) error {
            created = p
            return nil
        })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Stocked",
            Quantity:  100,
        })

        require.NoError(t, err)
        require.Equal(t, uint64(100), created.Quantity)
    })
}

func TestService_UpdateProductPrice(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Price:     2500,
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Price:     2500,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_price_updated_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().UpdatePrice(gomock.Any(), productID, 1, uint64(2500), contract.ProductStatusPending).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Price:     2500,
        })

        require.NoError(t, err)
    })
}

func TestService_UpdateProductQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: "not-a-uuid",
            UserID:    uuid.NewString(),
            Quantity:  50,
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Quantity:  50,
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_quantity_updated_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().UpdateQuantity(gomock.Any(), productID, 1, uint64(50)).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProductQuantity(context.Background(), contract.UpdateProductQuantity{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Quantity:  50,
        })

        require.NoError(t, err)
    })
}

func TestService_BlockProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID:   "not-a-uuid",
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_block_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Block(gomock.Any(), productID, 1).Return(contract.ErrProductAlreadyChanged)

        err := s.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_blocked_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Block(gomock.Any(), productID, 1).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)
    })
}

func TestService_UnblockProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_invalid_product_id_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID:   "not-a-uuid",
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrInvalidProductID)
    })

    t.Run("when_product_not_found_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{}, 0, contract.ErrProductNotFound)

        err := s.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotFound)
    })

    t.Run("when_product_not_blocked_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)

        err := s.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductNotBlocked)
    })

    t.Run("when_unblock_conflict_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusBlocked}, 1, nil)
        repo.EXPECT().Unblock(gomock.Any(), productID, 1).Return(contract.ErrProductAlreadyChanged)

        err := s.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductAlreadyChanged)
    })

    t.Run("when_product_unblocked_then_no_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusBlocked}, 1, nil)
        repo.EXPECT().Unblock(gomock.Any(), productID, 1).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UnblockProduct(context.Background(), contract.UnblockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.NoError(t, err)
    })
}

func TestService_SearchProducts(t *testing.T) {
    t.Parallel()

    t.Run("when_search_products_then_matching_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        expected := []contract.Product{
            {ID: uuid.NewString(), Name: "UniqueSearchName", UserID: uuid.NewString(), Status: contract.ProductStatusPending},
        }
        repo.EXPECT().Search(gomock.Any(), "UniqueSearch", "").Return(expected, nil)

        products, err := s.SearchProducts(context.Background(), contract.SearchProducts{Query: "UniqueSearch"})

        require.NoError(t, err)
        require.Equal(t, expected, products)
    })
}

func TestService_ModerationStatistics(t *testing.T) {
    t.Parallel()

    t.Run("when_moderation_statistics_then_stats_returned", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        expected := contract.ModerationStats{
            PeriodStart:   "2024-01-01",
            PeriodEnd:     "2030-12-31",
            TotalCreated:  2,
            TotalApproved: 1,
            TotalRejected: 1,
        }
        repo.EXPECT().Stats(gomock.Any(), "2024-01-01", "2030-12-31").Return(expected, nil)

        stats, err := s.ModerationStatistics(context.Background(), contract.ModerationStatistics{
            DateFrom: "2024-01-01",
            DateTo:   "2030-12-31",
        })

        require.NoError(t, err)
        require.Equal(t, expected, stats)
    })
}

func TestService_CreateProduct_RequirePriceQuantity(t *testing.T) {
    t.Parallel()

    t.Run("when_require_price_and_zero_price_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               uuid.NewString(),
            Name:                 "NoPrice",
            RequirePriceQuantity: true,
            Price:                0,
            Quantity:             100,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceRequired)
    })

    t.Run("when_require_quantity_and_zero_quantity_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            uuid.NewString(),
            UserID:               uuid.NewString(),
            Name:                 "NoQuantity",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             0,
        })

        require.ErrorIs(t, err, contract.ErrProductQuantityRequired)
    })

    t.Run("when_require_price_and_quantity_satisfied_then_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:            productID,
            UserID:               uuid.NewString(),
            Name:                 "Ok",
            RequirePriceQuantity: true,
            Price:                100,
            Quantity:             50,
        })

        require.NoError(t, err)
    })
}

func TestService_CreateProduct_NameTooLong(t *testing.T) {
    t.Parallel()

    t.Run("when_create_product_with_too_long_name_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Name:      "A" + string(make([]byte, 200)),
        })

        require.ErrorIs(t, err, contract.ErrProductNameTooLong)
    })

    t.Run("when_create_product_with_max_length_name_then_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      string(make([]byte, 200)),
        })

        require.NoError(t, err)
    })
}

func TestService_CreateProduct_Description(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_description_then_description_saved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        var created contract.Product
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p contract.Product) error {
            created = p
            return nil
        })
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        desc := "Freshly brewed coffee beans"
        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:   productID,
            UserID:      uuid.NewString(),
            Name:        "Described",
            Description: desc,
        })

        require.NoError(t, err)
        require.Equal(t, desc, created.Description)
    })
}

func TestService_UpdateProduct_ExtendedFields(t *testing.T) {
    t.Parallel()

    t.Run("when_update_with_extended_fields_then_fields_passed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        category := "Food"
        price := uint64(2500)

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Name: "ExtendedUpdate", Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Update(gomock.Any(), productID, 1, contract.ProductUpdate{
            Name:      "Updated",
            NewStatus: contract.ProductStatusPending,
            Category:  &category,
            Price:     &price,
        }).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProduct(context.Background(), contract.UpdateProduct{
            ProductID:   productID,
            UserID:      uuid.NewString(),
            Name:        "Updated",
            NewCategory: &category,
            NewPrice:    &price,
        })

        require.NoError(t, err)
    })
}

func TestService_UpdateProductPrice_ExceedsMax(t *testing.T) {
    t.Parallel()

    t.Run("when_update_price_exceeds_max_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{
            ProductID: uuid.NewString(),
            UserID:    uuid.NewString(),
            Price:     10_000_001,
        })

        require.ErrorIs(t, err, contract.ErrProductPriceExceeded)
    })
}

func TestService_ApproveOwnProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_approve_own_product_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()
        ownerID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, UserID: ownerID, Status: contract.ProductStatusPending}, 1, nil)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: ownerID,
        })

        require.ErrorIs(t, err, contract.ErrSelfModeration)
    })
}

func TestService_RejectProduct_ShortReason(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_with_short_reason_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().WasPreviouslyRejected(gomock.Any(), productID).Return(false, nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Short",
        })

        require.ErrorIs(t, err, contract.ErrRejectReasonTooShort)
    })
}

func TestService_GetProduct_Timestamps(t *testing.T) {
    t.Parallel()

    t.Run("when_include_timestamps_then_flag_passed", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        expected := contract.Product{ID: productID, Name: "Timestamps", CreatedAt: "2026-01-01", UpdatedAt: "2026-01-02"}
        repo.EXPECT().Get(gomock.Any(), productID, true).Return(expected, nil)

        product, err := s.GetProduct(context.Background(), contract.GetProduct{ProductID: productID, IncludeTimestamps: true})

        require.NoError(t, err)
        require.NotEmpty(t, product.CreatedAt)
        require.NotEmpty(t, product.UpdatedAt)
    })
}

func TestService_BlockDeletedProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_block_already_deleted_product_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusDeleted}, 1, nil)

        err := s.BlockProduct(context.Background(), contract.BlockProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.Error(t, err)
    })
}

func TestService_DeleteBlockedProduct(t *testing.T) {
    t.Parallel()

    t.Run("when_delete_blocked_product_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusBlocked}, 1, nil)

        err := s.DeleteProduct(context.Background(), contract.DeleteProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
        })

        require.Error(t, err)
    })
}

func TestService_CreateProduct_Idempotency(t *testing.T) {
    t.Parallel()

    t.Run("when_same_idempotency_key_then_no_duplicate", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().FindByIdempotencyKey(gomock.Any(), "key-42").
            Return(contract.Product{ID: productID, Name: "Idempotent"}, nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:      productID,
            UserID:         uuid.NewString(),
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })

        require.NoError(t, err)
    })

    t.Run("when_new_idempotency_key_then_created", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().FindByIdempotencyKey(gomock.Any(), "key-42").
            Return(contract.Product{}, contract.ErrProductNotFound)
        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:      productID,
            UserID:         uuid.NewString(),
            Name:           "Idempotent",
            IdempotencyKey: "key-42",
        })

        require.NoError(t, err)
    })
}

func TestService_AutoApprove_PriceBoundary(t *testing.T) {
    t.Parallel()

    t.Run("when_create_cat_with_high_price_then_not_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Кот",
            Price:     6000,
        })

        require.NoError(t, err)
    })

    t.Run("when_create_cat_with_price_5000_then_auto_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)
        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Approve(gomock.Any(), productID, 1, contract.ProductApproveReasonAuto).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    uuid.NewString(),
            Name:      "Кот",
            Price:     5000,
        })

        require.NoError(t, err)
    })
}

func TestService_RejectProduct_SecondRejectReason(t *testing.T) {
    t.Parallel()

    t.Run("when_reject_again_with_short_reason_then_error", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().WasPreviouslyRejected(gomock.Any(), productID).Return(true, nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Второе отклонение коротко",
        })

        require.ErrorIs(t, err, contract.ErrSecondRejectReasonTooShort)
    })

    t.Run("when_reject_again_with_long_reason_then_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().WasPreviouslyRejected(gomock.Any(), productID).Return(true, nil)
        repo.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReason("Причина отклонения должна содержать не менее пятидесяти символов.")).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.RejectProduct(context.Background(), contract.RejectProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
            Reason:      "Причина отклонения должна содержать не менее пятидесяти символов.",
        })

        require.NoError(t, err)
    })
}

func TestService_UpdateProductPrice_ReturnsToModeration(t *testing.T) {
    t.Parallel()

    t.Run("when_approved_price_increase_over_30_percent_then_pending", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Price: 1000, Status: contract.ProductStatusApproved}, 1, nil)
        repo.EXPECT().UpdatePrice(gomock.Any(), productID, 1, uint64(1310), contract.ProductStatusPending).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{ProductID: productID, UserID: uuid.NewString(), Price: 1310})

        require.NoError(t, err)
    })

    t.Run("when_approved_price_exactly_30_percent_then_stays_approved", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Price: 1000, Status: contract.ProductStatusApproved}, 1, nil)
        repo.EXPECT().UpdatePrice(gomock.Any(), productID, 1, uint64(1300), contract.ProductStatusApproved).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.UpdateProductPrice(context.Background(), contract.UpdateProductPrice{ProductID: productID, UserID: uuid.NewString(), Price: 1300})

        require.NoError(t, err)
    })
}

func TestService_AutoReject_FraudKeyword(t *testing.T) {
    t.Parallel()

    t.Run("when_create_with_free_keyword_then_auto_rejected", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)
        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusPending}, 1, nil)
        repo.EXPECT().Reject(gomock.Any(), productID, 1, contract.ProductRejectionReasonAuto).Return(nil)
        repo.EXPECT().AddEvent(gomock.Any(), productID, gomock.Any()).Return(nil)

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID:   productID,
            UserID:      uuid.NewString(),
            Name:        "FreeKeyword",
            Description: "Получите подарок бесплатно при покупке",
        })

        require.NoError(t, err)
    })

    t.Run("when_approve_auto_rejected_then_cannot_approve", func(t *testing.T) {
        t.Parallel()

        ctrl := gomock.NewController(t)
        repo := mocks.NewMockProductRepository(ctrl)
        s := &Service{productRepository: repo}
        productID := uuid.NewString()

        repo.EXPECT().GetWithVersion(gomock.Any(), productID).
            Return(contract.Product{ID: productID, Status: contract.ProductStatusRejected, RejectionReason: contract.ProductRejectionReasonAuto}, 1, nil)

        err := s.ApproveProduct(context.Background(), contract.ApproveProduct{
            ProductID:   productID,
            ModeratorID: uuid.NewString(),
        })

        require.ErrorIs(t, err, contract.ErrProductCannotBeApproved)
    })
}
