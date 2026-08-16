package products

import (
    "context"
    "math"
    "strings"
    "time"
    "unicode"
    "unicode/utf8"

    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

type Product struct {
    ID                string
    UserID            string
    Name              string
    Status            contract.ProductStatus
    ApproveReason     contract.ProductApproveReason
    RejectionReason   contract.ProductRejectionReason
    Category          string
    Price             uint64
    Quantity          uint64
    LowStockThreshold uint64
    Description       string
    IdempotencyKey    string
    Version           int
    CreatedAt         time.Time
    UpdatedAt         *time.Time
}

type Event struct {
    ID              string
    EntryID         string
    Event           contract.ProductEvent
    ModeratorID     string
    Name            string
    ApproveReason   contract.ProductApproveReason
    RejectionReason contract.ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Category        string
    Reason          string
}

func newCreatedEvent(entryID string, name string) Event {
    return Event{
        ID:      uuid.NewString(),
        EntryID: entryID,
        Event:   contract.EventProductCreated,
        Name:    name,
    }
}

func newAutoApprovedEvent(entryID string, name string) Event {
    return Event{
        ID:            uuid.NewString(),
        EntryID:       entryID,
        Event:         contract.EventProductAutoApproved,
        Name:          name,
        ApproveReason: contract.ProductApproveReasonAuto,
    }
}

func newUpdatedEvent(entryID string, name string) Event {
    return Event{
        ID:      uuid.NewString(),
        EntryID: entryID,
        Event:   contract.EventProductUpdated,
        Name:    name,
    }
}

func newApprovedEvent(entryID string, moderatorID string, name string, reason contract.ProductApproveReason) Event {
    return Event{
        ID:            uuid.NewString(),
        EntryID:       entryID,
        Event:         contract.EventProductApproved,
        ModeratorID:   moderatorID,
        Name:          name,
        ApproveReason: reason,
    }
}

func newRejectedEvent(entryID string, moderatorID string, name string, reason contract.ProductRejectionReason) Event {
    return Event{
        ID:              uuid.NewString(),
        EntryID:         entryID,
        Event:           contract.EventProductRejected,
        ModeratorID:     moderatorID,
        Name:            name,
        RejectionReason: reason,
    }
}

func newDeletedEvent(entryID string, name string, reason string) Event {
    return Event{
        ID:      uuid.NewString(),
        EntryID: entryID,
        Event:   contract.EventProductDeleted,
        Name:    name,
        Reason:  reason,
    }
}

func newRestoredEvent(entryID string, name string) Event {
    return Event{
        ID:      uuid.NewString(),
        EntryID: entryID,
        Event:   contract.EventProductRestored,
        Name:    name,
    }
}

func newPriceChangedEvent(entryID string, price uint64) Event {
    return Event{
        ID:      uuid.NewString(),
        EntryID: entryID,
        Event:   contract.EventProductPriceChanged,
        Price:   price,
    }
}

func newQuantityChangedEvent(entryID string, quantity uint64) Event {
    return Event{
        ID:       uuid.NewString(),
        EntryID:  entryID,
        Event:    contract.EventProductQuantityChanged,
        Quantity: quantity,
    }
}

func newBlockedEvent(entryID string, moderatorID string, name string, reason string) Event {
    return Event{
        ID:          uuid.NewString(),
        EntryID:     entryID,
        Event:       contract.EventProductBlocked,
        ModeratorID: moderatorID,
        Name:        name,
        Reason:      reason,
    }
}

func newUnblockedEvent(entryID string, moderatorID string, name string) Event {
    return Event{
        ID:          uuid.NewString(),
        EntryID:     entryID,
        Event:       contract.EventProductUnblocked,
        ModeratorID: moderatorID,
        Name:        name,
    }
}

// ProductRepository инкапсулирует работу с хранилищем товаров.
type ProductRepository interface {
    Create(ctx context.Context, product Product, events []Event) error
    Get(ctx context.Context, productID string) (Product, error)
    Update(ctx context.Context, product Product, events []Event) error
    GetHistory(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]Event, error)
    ListByStatus(ctx context.Context, status contract.ProductStatus, page uint64, limit uint64) ([]Product, error)
    List(ctx context.Context, status contract.ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]Product, error)
    Search(ctx context.Context, query string, searchIn string) ([]Product, error)
    CountEventsByType(ctx context.Context, dateFrom string, dateTo string) (map[contract.ProductEvent]uint64, error)
    ModeratorStats(ctx context.Context, dateFrom string, dateTo string) ([]ModeratorStatData, error)
}

type ModeratorStatData struct {
    ModeratorID   string
    TotalApproved uint64
    TotalRejected uint64
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

const maxProductPrice = uint64(10_000_000)

func validateProductPrice(price uint64) error {
    if price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    return nil
}

func priceChangeExceeds30Percent(oldPrice uint64, newPrice uint64) bool {
    if oldPrice == 0 {
        return false
    }

    change := math.Abs(float64(newPrice)-float64(oldPrice)) / float64(oldPrice)

    return change > 0.30
}

func newAutoRejectedEvent(entryID string, name string) Event {
    return Event{
        ID:              uuid.NewString(),
        EntryID:         entryID,
        Event:           contract.EventProductRejected,
        Name:            name,
        RejectionReason: contract.ProductRejectionReasonAuto,
    }
}

func hasFraudulentKeyword(description string) bool {
    lower := strings.ToLower(description)

    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func validateProductName(name string) error {    if utf8.RuneCountInString(name) > 200 {
        return contract.ErrProductNameTooLong
    }

    for _, r := range name {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) ||
            r == '-' || r == '_' || r == '.' {
            continue
        }

        return contract.ErrProductNameInvalidChars
    }

    return nil
}

func toContractProduct(product Product) contract.Product {    return contract.Product{
        ID:                product.ID,
        Name:              product.Name,
        UserID:            product.UserID,
        Status:            product.Status,
        ApproveReason:     product.ApproveReason,
        RejectionReason:   product.RejectionReason,
        Category:          product.Category,
        Price:             product.Price,
        Quantity:          product.Quantity,
        LowStockThreshold: product.LowStockThreshold,
        Description:       product.Description,
    }
}

type Service struct {
    productRepository ProductRepository
}

type Option func(*Service)

// WithProductRepository позволяет подменить репозиторий в тестах.
func WithProductRepository(repository ProductRepository) Option {
    return func(s *Service) {
        s.productRepository = repository
    }
}

func NewService(ctx context.Context, databaseURL string, opts ...Option) (*Service, error) {
    s := &Service{}

    for _, opt := range opts {
        opt(s)
    }

    if s.productRepository == nil {
        repository, err := newProductRepository(ctx, databaseURL)
        if err != nil {
            return nil, err
        }

        s.productRepository = repository
    }

    return s, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := normalizeName(params.Name)
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if err := validateProductName(name); err != nil {
        return err
    }

    if params.RequirePriceQuantity {
        if params.Price == 0 {
            return contract.ErrProductPriceRequired
        }

        if params.Quantity == 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    if err := validateProductPrice(params.Price); err != nil {
        return err
    }

    status := contract.ProductStatusPending
    approveReason := contract.ProductApproveReason("")
    rejectionReason := contract.ProductRejectionReason("")
    events := []Event{newCreatedEvent(params.ProductID, name)}

    if hasFraudulentKeyword(params.Description) {
        status = contract.ProductStatusRejected
        rejectionReason = contract.ProductRejectionReasonAuto
        events = append(events, newAutoRejectedEvent(params.ProductID, name))
    } else if (name == "Кот" || name == "Собака") && params.Price <= 5000 {
        status = contract.ProductStatusApproved
        approveReason = contract.ProductApproveReasonAuto
        events = append(events, newAutoApprovedEvent(params.ProductID, name))
    }

    err := s.productRepository.Create(ctx, Product{
        ID:               params.ProductID,
        UserID:           params.UserID,
        Name:             name,
        Status:           status,
        ApproveReason:    approveReason,
        RejectionReason:  rejectionReason,
        Category:         params.Category,
        Price:            params.Price,
        Quantity:         params.Quantity,
        LowStockThreshold: params.LowStockThreshold,
        Description:       params.Description,
        IdempotencyKey:    params.IdempotencyKey,
        Version:           1,
    }, events)
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    name := normalizeName(params.Name)
    if err := validateProductName(name); err != nil {
        return err
    }

    nameChanged := name != product.Name
    if !nameChanged && params.NewCategory == nil && params.NewPrice == nil && params.NewQuantity == nil && params.NewDescription == nil {
        return contract.ErrProductNameNotChanged
    }

    if nameChanged {
        product.Name = name
    }

    if params.NewCategory != nil {
        product.Category = *params.NewCategory
    }

    if params.NewPrice != nil {
        if err := validateProductPrice(*params.NewPrice); err != nil {
            return err
        }

        product.Price = *params.NewPrice
    }

    if params.NewQuantity != nil {
        product.Quantity = *params.NewQuantity
    }

    if params.NewDescription != nil {
        product.Description = *params.NewDescription
    }

    if hasFraudulentKeyword(product.Description) {
        product.Status = contract.ProductStatusRejected
        product.ApproveReason = contract.ProductApproveReason("")
        product.RejectionReason = contract.ProductRejectionReasonAuto
    } else {
        switch product.Status {
        case contract.ProductStatusApproved:
            product.Status = contract.ProductStatusPending
            product.ApproveReason = contract.ProductApproveReason("")
        case contract.ProductStatusRejected:
            product.Status = contract.ProductStatusPending
            product.RejectionReason = contract.ProductRejectionReason("")
        }
    }

    err = s.productRepository.Update(ctx, product, []Event{newUpdatedEvent(product.ID, product.Name)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if err := validateProductPrice(params.Price); err != nil {
        return err
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    oldPrice := product.Price
    product.Price = params.Price

    if priceChangeExceeds30Percent(oldPrice, params.Price) {
        product.Status = contract.ProductStatusPending
        product.ApproveReason = contract.ProductApproveReason("")
        product.RejectionReason = contract.ProductRejectionReason("")
    }

    err = s.productRepository.Update(ctx, product, []Event{newPriceChangedEvent(product.ID, params.Price)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    product.Quantity = params.Quantity

    err = s.productRepository.Update(ctx, product, []Event{newQuantityChangedEvent(product.ID, params.Quantity)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.UserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if product.RejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if product.Status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    approveReason := contract.ProductApproveReason(params.Reason)
    if approveReason == "" {
        approveReason = contract.ProductApproveReasonModerator
    }

    product.Status = contract.ProductStatusApproved
    product.ApproveReason = approveReason

    err = s.productRepository.Update(ctx, product, []Event{newApprovedEvent(product.ID, params.ModeratorID, product.Name, approveReason)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    rejectionReason := contract.ProductRejectionReason(params.Reason)
    if rejectionReason != "" {
        if utf8.RuneCountInString(params.Reason) < 10 {
            return contract.ErrRejectReasonTooShort
        }

        priorEvents, err := s.productRepository.GetHistory(ctx, params.ProductID, contract.EventProductRejected, "", "")
        if err != nil {
            return err
        }

        if len(priorEvents) > 0 && utf8.RuneCountInString(params.Reason) < 50 {
            return contract.ErrSecondRejectReasonTooShort
        }
    } else {
        rejectionReason = contract.ProductRejectionReasonModerator
    }

    product.Status = contract.ProductStatusRejected
    product.RejectionReason = rejectionReason

    err = s.productRepository.Update(ctx, product, []Event{newRejectedEvent(product.ID, params.ModeratorID, product.Name, rejectionReason)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if product.Status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    product.Status = contract.ProductStatusDeleted

    err = s.productRepository.Update(ctx, product, []Event{newDeletedEvent(product.ID, product.Name, params.Reason)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    product.Status = contract.ProductStatusPending

    err = s.productRepository.Update(ctx, product, []Event{newRestoredEvent(product.ID, product.Name)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    if product.Status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    product.Status = contract.ProductStatusBlocked

    err = s.productRepository.Update(ctx, product, []Event{newBlockedEvent(product.ID, params.ModeratorID, product.Name, params.Reason)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return err
    }

    product.Status = contract.ProductStatusPending

    err = s.productRepository.Update(ctx, product, []Event{newUnblockedEvent(product.ID, params.ModeratorID, product.Name)})
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        return contract.Product{}, err
    }

    result := toContractProduct(product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt.Format(time.RFC3339)
        if product.UpdatedAt != nil {
            result.UpdatedAt = product.UpdatedAt.Format(time.RFC3339)
        }
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    products, err := s.productRepository.ListByStatus(ctx, contract.ProductStatusPending, params.Page, params.Limit)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.productRepository.ListByStatus(ctx, contract.ProductStatusRejected, params.Page, params.Limit)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    products, err := s.productRepository.List(ctx, params.Status, params.Category, params.PriceFrom, params.PriceTo, params.SortBy, params.SortOrder, params.CreatedFrom, params.CreatedTo)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.productRepository.Search(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, toContractProduct(product))
    }

    return result, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    events, err := s.productRepository.GetHistory(ctx, params.ProductID, params.EventType, params.DateFrom, params.DateTo)
    if err != nil {
        return nil, err
    }

    rows := make([]contract.ProductHistoryRow, 0, len(events))
    for _, event := range events {
        row := contract.ProductHistoryRow{
            Event:           event.Event,
            ModeratorID:     event.ModeratorID,
            Name:            event.Name,
            ApproveReason:   event.ApproveReason,
            RejectionReason: event.RejectionReason,
            Price:           event.Price,
            Quantity:        event.Quantity,
            Category:        event.Category,
            Reason:          event.Reason,
        }

        if event.Event != contract.EventProductQuantityChanged && event.Event != contract.EventProductPriceChanged {
            row.ID = event.ID
        }

        rows = append(rows, row)
    }

    return rows, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    counts, err := s.productRepository.CountEventsByType(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    moderators, err := s.productRepository.ModeratorStats(ctx, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    byModerator := make([]contract.ModeratorStat, 0, len(moderators))
    for _, m := range moderators {
        byModerator = append(byModerator, contract.ModeratorStat{
            ModeratorID:   m.ModeratorID,
            TotalApproved: m.TotalApproved,
            TotalRejected: m.TotalRejected,
        })
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  counts[contract.EventProductCreated],
        TotalApproved: counts[contract.EventProductApproved] + counts[contract.EventProductAutoApproved],
        TotalRejected: counts[contract.EventProductRejected],
        ByModerator:   byModerator,
    }, nil
}
