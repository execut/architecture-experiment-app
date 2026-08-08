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

        err := s.CreateProduct(context.Background(), contract.CreateProduct{
            ProductID: productID,
            UserID:    userID,
            Name:      "Coffee",
        })

        require.NoError(t, err)
    })
}

