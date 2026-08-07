package products

import (
    "context"
    "errors"
    "strings"
    "time"
    "unicode"

    "architecture-bricks/contract"

    "github.com/google/uuid"
)

var _ contract.Application = (*Service)(nil)

const maxProductPrice uint64 = 10_000_000

type Service struct {
    productRepository *ProductRepository
    eventRepository   *EventRepository
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    productRepository, err := NewProductRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    eventRepository, err := NewEventRepository(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{productRepository: productRepository, eventRepository: eventRepository}, nil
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

    if len([]rune(name)) > 200 {
        return contract.ErrProductNameTooLong
    }

    if !isValidName(name) {
        return contract.ErrProductNameInvalidChars
    }

    if params.IdempotencyKey != "" {
        exists, err := s.productRepository.ExistsByIdempotencyKey(ctx, params.IdempotencyKey)
        if err != nil {
            return err
        }

        if exists {
            return nil
        }
    }

    if params.RequirePriceQuantity {
        if params.Price == 0 {
            return contract.ErrProductPriceRequired
        }

        if params.Quantity == 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    status := string(contract.ProductStatusPending)
    approveReason := ""
    rejectionReason := ""
    if containsFraudKeyword(params.Description) {
        status = string(contract.ProductStatusRejected)
        rejectionReason = string(contract.ProductRejectionReasonAuto)
    } else if (name == "Кот" || name == "Собака") && params.Price <= 5000 {
        status = string(contract.ProductStatusApproved)
        approveReason = string(contract.ProductApproveReasonAuto)
    }

    product := Product{
        ID:              params.ProductID,
        UserID:          params.UserID,
        Name:            name,
        Category:        params.Category,
        Price:           params.Price,
        Quantity:        params.Quantity,
        Description:     params.Description,
        Status:          status,
        ApproveReason:   approveReason,
        RejectionReason: rejectionReason,
        IdempotencyKey:  params.IdempotencyKey,
        Version:         1,
    }

    if err := s.productRepository.Create(ctx, product); err != nil {
        if errors.Is(err, errProductAlreadyExists) {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    now := time.Now()
    createdEvent := map[string]interface{}{"name": name}
    if err := s.eventRepository.Add(ctx, params.ProductID, string(contract.EventProductCreated), createdEvent, now); err != nil {
        return err
    }

    if approveReason != "" {
        autoEvent := map[string]interface{}{"name": name, "approve_reason": approveReason}
        if err := s.eventRepository.Add(ctx, params.ProductID, string(contract.EventProductAutoApproved), autoEvent, now.Add(time.Nanosecond)); err != nil {
            return err
        }
    }

    if rejectionReason != "" {
        autoEvent := map[string]interface{}{"name": name, "rejection_reason": rejectionReason}
        if err := s.eventRepository.Add(ctx, params.ProductID, string(contract.EventProductRejected), autoEvent, now.Add(time.Nanosecond)); err != nil {
            return err
        }
    }

    return nil
}

func containsFraudKeyword(description string) bool {
    lower := strings.ToLower(description)

    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func normalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func priceChangeExceeds30Percent(oldPrice uint64, newPrice uint64) bool {
    if oldPrice == 0 {
        return false
    }

    if newPrice*100 > oldPrice*130 {
        return true
    }

    if newPrice*100 < oldPrice*70 {
        return true
    }

    return false
}

func isValidName(name string) bool {    for _, r := range name {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
            continue
        }

        return false
    }

    return true
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    name := normalizeName(params.Name)

    category := product.Category
    if params.NewCategory != nil {
        category = *params.NewCategory
    }

    price := product.Price
    if params.NewPrice != nil {
        price = *params.NewPrice
    }

    quantity := product.Quantity
    if params.NewQuantity != nil {
        quantity = *params.NewQuantity
    }

    description := product.Description
    if params.NewDescription != nil {
        description = *params.NewDescription
    }

    if product.Name == name && category == product.Category && price == product.Price && quantity == product.Quantity && description == product.Description {
        return contract.ErrProductNameNotChanged
    }

    newStatus := product.Status
    approveReason := product.ApproveReason
    rejectionReason := product.RejectionReason

    if containsFraudKeyword(description) {
        newStatus = string(contract.ProductStatusRejected)
        rejectionReason = string(contract.ProductRejectionReasonAuto)
        approveReason = ""
    } else {
        if product.Status == string(contract.ProductStatusApproved) {
            newStatus = string(contract.ProductStatusPending)
            approveReason = ""
        }

        if product.Status == string(contract.ProductStatusRejected) {
            newStatus = string(contract.ProductStatusPending)
            rejectionReason = ""
        }
    }

    if err := s.productRepository.Update(ctx, product.ID, name, newStatus, approveReason, rejectionReason, category, price, quantity, description, product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    updatedEvent := map[string]interface{}{"name": name}
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductUpdated), updatedEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if params.Price > maxProductPrice {
        return contract.ErrProductPriceExceeded
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    newStatus := product.Status
    approveReason := product.ApproveReason
    rejectionReason := product.RejectionReason
    if priceChangeExceeds30Percent(product.Price, params.Price) {
        newStatus = string(contract.ProductStatusPending)
        approveReason = ""
        rejectionReason = ""
    }

    if err := s.productRepository.UpdatePrice(ctx, product.ID, newStatus, approveReason, rejectionReason, params.Price, product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    priceEvent := map[string]interface{}{"price": params.Price}
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductPriceChanged), priceEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if err := s.productRepository.UpdateQuantity(ctx, product.ID, params.Quantity, product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    quantityEvent := map[string]interface{}{"quantity": params.Quantity}
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductQuantityChanged), quantityEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if params.ModeratorID == product.UserID {
        return contract.ErrSelfModeration
    }

    if product.RejectionReason == string(contract.ProductRejectionReasonAuto) {
        return contract.ErrProductCannotBeApproved
    }

    if product.Status == string(contract.ProductStatusApproved) {
        return contract.ErrProductAlreadyApproved
    }

    approveReason := string(contract.ProductApproveReasonModerator)
    if params.Reason != "" {
        approveReason = params.Reason
    }

    if err := s.productRepository.Approve(ctx, product.ID, string(contract.ProductStatusApproved), approveReason, product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    approveEvent := map[string]interface{}{
        "name":           product.Name,
        "moderator_id":   params.ModeratorID,
        "approve_reason": approveReason,
    }
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductApproved), approveEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if product.Status == string(contract.ProductStatusRejected) {
        return contract.ErrProductAlreadyRejected
    }

    rejectionReason := string(contract.ProductRejectionReasonModerator)
    if params.Reason != "" {
        rejectedBefore, err := s.eventRepository.CountByTypeForProduct(ctx, product.ID, string(contract.EventProductRejected))
        if err != nil {
            return err
        }

        rejectionReason = params.Reason
        minLength := 10
        if rejectedBefore > 0 {
            minLength = 50
        }

        if len([]rune(rejectionReason)) < minLength {
            if rejectedBefore > 0 {
                return contract.ErrSecondRejectReasonTooShort
            }

            return contract.ErrRejectReasonTooShort
        }
    }

    if err := s.productRepository.Reject(ctx, product.ID, string(contract.ProductStatusRejected), rejectionReason, product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    rejectEvent := map[string]interface{}{
        "name":             product.Name,
        "moderator_id":     params.ModeratorID,
        "rejection_reason": rejectionReason,
    }
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductRejected), rejectEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if product.Status == string(contract.ProductStatusBlocked) {
        return contract.ErrProductBlocked
    }

    if product.Status == string(contract.ProductStatusDeleted) {
        return contract.ErrProductAlreadyDeleted
    }

    if err := s.productRepository.Delete(ctx, product.ID, string(contract.ProductStatusDeleted), product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    deleteEvent := map[string]interface{}{
        "name":   product.Name,
        "reason": params.Reason,
    }
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductDeleted), deleteEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if product.Status != string(contract.ProductStatusDeleted) {
        return contract.ErrProductNotDeleted
    }

    if err := s.productRepository.Restore(ctx, product.ID, string(contract.ProductStatusPending), product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if product.Status == string(contract.ProductStatusDeleted) {
        return contract.ErrProductNotDeleted
    }

    if err := s.productRepository.Block(ctx, product.ID, string(contract.ProductStatusBlocked), product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    blockEvent := map[string]interface{}{
        "moderator_id": params.ModeratorID,
        "reason":       params.Reason,
    }
    if err := s.eventRepository.Add(ctx, product.ID, string(contract.EventProductBlocked), blockEvent, time.Now()); err != nil {
        return err
    }

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if err := s.productRepository.Unblock(ctx, product.ID, string(contract.ProductStatusPending), product.Version); err != nil {
        if errors.Is(err, errProductAlreadyChanged) {
            return contract.ErrProductAlreadyChanged
        }

        return err
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.Product{}, contract.ErrInvalidProductID
    }

    product, err := s.productRepository.Get(ctx, params.ProductID)
    if err != nil {
        if errors.Is(err, errProductNotFound) {
            return contract.Product{}, contract.ErrProductNotFound
        }

        return contract.Product{}, err
    }

    result := productToContract(product)
    if params.IncludeTimestamps {
        result.CreatedAt = product.CreatedAt.Format(time.RFC3339)
        if product.UpdatedAt != nil {
            result.UpdatedAt = product.UpdatedAt.Format(time.RFC3339)
        }
    }

    return result, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    var products []Product
    var err error

    if params.Limit > 0 {
        offset := uint64(0)
        if params.Page > 0 {
            offset = (params.Page - 1) * params.Limit
        }

        products, err = s.productRepository.ListByStatusPaginated(ctx, string(contract.ProductStatusPending), params.Limit, offset)
    } else {
        products, err = s.productRepository.ListByStatus(ctx, string(contract.ProductStatusPending))
    }

    if err != nil {
        return nil, err
    }

    return productsToContract(products), nil
}

func productsToContract(products []Product) []contract.Product {
    result := make([]contract.Product, 0, len(products))
    for _, product := range products {
        result = append(result, productToContract(product))
    }

    return result
}

func productToContract(product Product) contract.Product {
    return contract.Product{
        ID:              product.ID,
        Name:            product.Name,
        UserID:          product.UserID,
        Category:        product.Category,
        Price:           product.Price,
        Quantity:        product.Quantity,
        Description:     product.Description,
        Status:          contract.ProductStatus(product.Status),
        ApproveReason:   contract.ProductApproveReason(product.ApproveReason),
        RejectionReason: contract.ProductRejectionReason(product.RejectionReason),
    }
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    products, err := s.productRepository.ListByStatus(ctx, string(contract.ProductStatusRejected))
    if err != nil {
        return nil, err
    }

    return productsToContract(products), nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    sortBy := ""
    switch params.SortBy {
    case "price", "created_at":
        sortBy = params.SortBy
    }

    sortOrder := "asc"
    if params.SortOrder == "desc" {
        sortOrder = "desc"
    }

    createdFrom, err := time.Parse("2006-01-02", params.CreatedFrom)
    if err != nil {
        createdFrom = time.Time{}
    }

    createdTo, err := time.Parse("2006-01-02", params.CreatedTo)
    if err != nil {
        createdTo = time.Time{}
    } else {
        createdTo = createdTo.AddDate(0, 0, 1)
    }

    products, err := s.productRepository.ListFiltered(ctx, string(params.Status), params.Category, params.PriceFrom, params.PriceTo, createdFrom, createdTo, sortBy, sortOrder)
    if err != nil {
        return nil, err
    }

    return productsToContract(products), nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    products, err := s.productRepository.Search(ctx, params.Query, params.SearchIn)
    if err != nil {
        return nil, err
    }

    return productsToContract(products), nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    from, err := time.Parse("2006-01-02", params.DateFrom)
    if err != nil {
        from = time.Time{}
    }

    to, err := time.Parse("2006-01-02", params.DateTo)
    if err != nil {
        to = time.Time{}
    } else {
        to = to.AddDate(0, 0, 1)
    }

    events, err := s.eventRepository.ListByProduct(ctx, params.ProductID, string(params.EventType), from, to)
    if err != nil {
        return nil, err
    }

    rows := make([]contract.ProductHistoryRow, 0, len(events))
    for _, event := range events {
        rows = append(rows, productHistoryRowFromEvent(event))
    }

    return rows, nil
}

func productHistoryRowFromEvent(event Event) contract.ProductHistoryRow {
    row := contract.ProductHistoryRow{
        Event: contract.ProductEvent(event.Event),
    }

    if _, hasName := event.Payload["name"]; hasName {
        row.ID = event.ID
    }

    if value, ok := event.Payload["name"].(string); ok {
        row.Name = value
    }

    if value, ok := event.Payload["moderator_id"].(string); ok {
        row.ModeratorID = value
    }

    if value, ok := event.Payload["approve_reason"].(string); ok {
        row.ApproveReason = contract.ProductApproveReason(value)
    }

    if value, ok := event.Payload["rejection_reason"].(string); ok {
        row.RejectionReason = contract.ProductRejectionReason(value)
    }

    if value, ok := event.Payload["price"].(float64); ok {
        row.Price = uint64(value)
    }

    if value, ok := event.Payload["quantity"].(float64); ok {
        row.Quantity = uint64(value)
    }

    if value, ok := event.Payload["reason"].(string); ok {
        row.Reason = value
    }

    return row
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    from, err := time.Parse("2006-01-02", params.DateFrom)
    if err != nil {
        from = time.Time{}
    }

    to, err := time.Parse("2006-01-02", params.DateTo)
    if err != nil {
        to = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
    } else {
        to = to.AddDate(0, 0, 1)
    }

    totalCreated, err := s.eventRepository.CountByType(ctx, string(contract.EventProductCreated), from, to)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    totalApproved, err := s.eventRepository.CountByType(ctx, string(contract.EventProductApproved), from, to)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    totalRejected, err := s.eventRepository.CountByType(ctx, string(contract.EventProductRejected), from, to)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    counts, err := s.eventRepository.CountModerationByModerator(ctx, string(contract.EventProductApproved), string(contract.EventProductRejected), from, to)
    if err != nil {
        return contract.ModerationStats{}, err
    }

    byModerator := make([]contract.ModeratorStat, 0, len(counts))
    for _, count := range counts {
        byModerator = append(byModerator, contract.ModeratorStat{
            ModeratorID:    count.ModeratorID,
            TotalApproved:  count.Approved,
            TotalRejected:  count.Rejected,
            AvgTimeSeconds: 0,
        })
    }

    return contract.ModerationStats{
        PeriodStart:   params.DateFrom,
        PeriodEnd:     params.DateTo,
        TotalCreated:  totalCreated,
        TotalApproved: totalApproved,
        TotalRejected: totalRejected,
        ByModerator:   byModerator,
    }, nil
}
