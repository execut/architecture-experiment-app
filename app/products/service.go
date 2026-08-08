package products

import (
	"context"
	"strings"

	"architecture-bricks/contract"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
	productRepository *ProductRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	productRepository := NewProductRepository(pool)

	return &Service{
		productRepository: productRepository,
	}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	params.Name = normalizeName(params.Name)

	if params.Name == "" {
		return contract.ErrProductNameRequired
	}

	if len([]rune(params.Name)) > 200 {
		return contract.ErrProductNameTooLong
	}

	if params.RequirePriceQuantity {
		if params.Price == 0 {
			return contract.ErrProductPriceRequired
		}

		if params.Quantity == 0 {
			return contract.ErrProductQuantityRequired
		}
	}

	if params.Price > maxProductPrice {
		return contract.ErrProductPriceExceeded
	}

	status := contract.ProductStatusPending
	var approveReason contract.ProductApproveReason
	var rejectionReason contract.ProductRejectionReason

	if containsFraudKeyword(params.Description) {
		status = contract.ProductStatusRejected
		rejectionReason = contract.ProductRejectionReasonAuto
	} else if (params.Name == "Кот" || params.Name == "Собака") && params.Price <= 5000 {
		status = contract.ProductStatusApproved
		approveReason = contract.ProductApproveReasonAuto
	}

	return s.productRepository.Create(ctx, params, status, approveReason, rejectionReason)
}

func containsFraudKeyword(description string) bool {
	lower := strings.ToLower(description)

	return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	params.Name = normalizeName(params.Name)

	if params.Name == "" {
		return contract.ErrProductNameRequired
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	nameChanged := params.Name != "" && params.Name != product.Name
	hasOtherChanges := params.NewCategory != nil || params.NewPrice != nil || params.NewQuantity != nil || params.NewDescription != nil

	if !nameChanged && !hasOtherChanges {
		return contract.ErrProductNameNotChanged
	}

	if params.NewPrice != nil && *params.NewPrice > maxProductPrice {
		return contract.ErrProductPriceExceeded
	}

	autoReject := params.NewDescription != nil && containsFraudKeyword(*params.NewDescription)

	resetModeration := !autoReject && (product.Status == contract.ProductStatusApproved || product.Status == contract.ProductStatusRejected) && nameChanged

	return s.productRepository.Update(ctx, params, version, resetModeration, autoReject)
}
func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	if params.Price > maxProductPrice {
		return contract.ErrProductPriceExceeded
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	diff := uint64(0)
	if params.Price > product.Price {
		diff = params.Price - product.Price
	} else {
		diff = product.Price - params.Price
	}

	resetModeration := product.Price > 0 && diff > product.Price*3/10

	return s.productRepository.UpdatePrice(ctx, params.ProductID, params.Price, version, resetModeration)
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	_, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	return s.productRepository.UpdateQuantity(ctx, params.ProductID, params.Quantity, version)
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.ModeratorID); err != nil {
		return contract.ErrInvalidUserID
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	if params.ModeratorID == product.UserID {
		return contract.ErrSelfModeration
	}

	if product.RejectionReason == contract.ProductRejectionReasonAuto {
		return contract.ErrProductCannotBeApproved
	}

	if product.Status == contract.ProductStatusApproved {
		return contract.ErrProductAlreadyApproved
	}

	approveReason := contract.ProductApproveReasonModerator
	if params.Reason != "" {
		approveReason = contract.ProductApproveReason(params.Reason)
	}

	return s.productRepository.Approve(ctx, params.ProductID, product.Name, params.ModeratorID, approveReason, version)
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.ModeratorID); err != nil {
		return contract.ErrInvalidUserID
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	if product.Status == contract.ProductStatusRejected {
		return contract.ErrProductAlreadyRejected
	}

	if params.Reason != "" {
		history, err := s.productRepository.History(ctx, params.ProductID, contract.EventProductRejected, "", "")
		if err != nil {
			return err
		}

		if len(history) > 0 {
			if len([]rune(params.Reason)) < 50 {
				return contract.ErrSecondRejectReasonTooShort
			}
		} else if len([]rune(params.Reason)) < 10 {
			return contract.ErrRejectReasonTooShort
		}
	}

	rejectionReason := contract.ProductRejectionReasonModerator
	if params.Reason != "" {
		rejectionReason = contract.ProductRejectionReason(params.Reason)
	}

	return s.productRepository.Reject(ctx, params.ProductID, product.Name, params.ModeratorID, rejectionReason, version)
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	if product.Status == contract.ProductStatusDeleted {
		return contract.ErrProductAlreadyDeleted
	}

	if product.Status == contract.ProductStatusBlocked {
		return contract.ErrProductBlocked
	}

	return s.productRepository.Delete(ctx, params.ProductID, params.Reason, version)
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.UserID); err != nil {
		return contract.ErrInvalidUserID
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	if product.Status != contract.ProductStatusDeleted {
		return contract.ErrProductNotDeleted
	}

	return s.productRepository.Restore(ctx, params.ProductID, version)
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.ModeratorID); err != nil {
		return contract.ErrInvalidUserID
	}

	product, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	if product.Status == contract.ProductStatusDeleted {
		return contract.ErrProductAlreadyDeleted
	}

	return s.productRepository.Block(ctx, params.ProductID, params.Reason, version)
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.ErrInvalidProductID
	}

	if _, err := uuid.Parse(params.ModeratorID); err != nil {
		return contract.ErrInvalidUserID
	}

	_, version, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return err
	}

	return s.productRepository.Unblock(ctx, params.ProductID, version)
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return contract.Product{}, contract.ErrInvalidProductID
	}

	product, _, err := s.productRepository.Get(ctx, params.ProductID)
	if err != nil {
		return contract.Product{}, err
	}

	if !params.IncludeTimestamps {
		product.CreatedAt = ""
		product.UpdatedAt = ""
	}

	return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
	return s.productRepository.Pending(ctx, params.Page, params.Limit)
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
	return s.productRepository.Rejected(ctx)
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	return s.productRepository.List(ctx, params)
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
	return s.productRepository.Search(ctx, params.Query, params.SearchIn)
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
	if _, err := uuid.Parse(params.ProductID); err != nil {
		return nil, contract.ErrInvalidProductID
	}

	return s.productRepository.History(ctx, params.ProductID, params.EventType, params.DateFrom, params.DateTo)
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
	return s.productRepository.ModerationStatistics(ctx, params.DateFrom, params.DateTo)
}

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

const maxProductPrice uint64 = 10_000_000
