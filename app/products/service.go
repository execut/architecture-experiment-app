package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "time"
    "unicode/utf8"

    "architecture-bricks/contract"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

var _ contract.Application = (*Service)(nil)

type Service struct {
    pool *pgxpool.Pool
}

func NewService(ctx context.Context, databaseURL string) (*Service, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{pool: pool}, nil
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return contract.ErrInvalidProductID
    }

    if _, err := uuid.Parse(params.UserID); err != nil {
        return contract.ErrInvalidUserID
    }

    name := strings.Join(strings.Fields(params.Name), " ")
    if name == "" {
        return contract.ErrProductNameRequired
    }

    if utf8.RuneCountInString(name) > 200 {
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

    var pendingCount int
    if err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE user_id = $1 AND status = $2`,
        params.UserID, contract.ProductStatusPending).Scan(&pendingCount); err != nil {
        return err
    }
    if pendingCount >= 4 {
        return contract.ErrTooManyPendingProducts
    }

    status := contract.ProductStatusPending
    approveReason := ""
    rejectionReason := ""
    if (name == "Кот" || name == "Собака") && params.Price <= 5000 {
        status = contract.ProductStatusApproved
        approveReason = string(contract.ProductApproveReasonAuto)
    }
    if isFraudulentDescription(params.Description) {
        status = contract.ProductStatusRejected
        rejectionReason = string(contract.ProductRejectionReasonAuto)
    }

    var res pgconn.CommandTag
    var err error
    if params.IdempotencyKey != "" {
        res, err = s.pool.Exec(ctx,
            `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, idempotency_key)
             VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
             ON CONFLICT (idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING`,
            params.ProductID, name, params.UserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.Description, params.IdempotencyKey)
    } else {
        res, err = s.pool.Exec(ctx,
            `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
            params.ProductID, name, params.UserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.Description)
    }
    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return contract.ErrProductAlreadyExists
        }

        return err
    }

    if res.RowsAffected() == 0 {
        return nil
    }

    if err := s.writeEvent(ctx, params.ProductID, contract.EventProductCreated, map[string]any{"name": name}); err != nil {
        return err
    }

    if status == contract.ProductStatusApproved {
        if err := s.writeEvent(ctx, params.ProductID, contract.EventProductAutoApproved, map[string]any{
            "name":           name,
            "approve_reason": approveReason,
        }); err != nil {
            return err
        }
    }

    if status == contract.ProductStatusRejected && rejectionReason == string(contract.ProductRejectionReasonAuto) {
        if err := s.writeEvent(ctx, params.ProductID, contract.EventProductRejected, map[string]any{
            "name":             name,
            "rejection_reason": rejectionReason,
        }); err != nil {
            return err
        }
    }

    return nil
}

func isFraudulentDescription(description string) bool {
    lower := strings.ToLower(description)
    for _, keyword := range []string{"бесплатно", "гарантия 100%"} {
        if strings.Contains(lower, keyword) {
            return true
        }
    }

    return false
}

func (s *Service) writeEvent(ctx context.Context, entryID string, eventType contract.ProductEvent, payload map[string]any) error {
    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = s.pool.Exec(ctx,
        `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), entryID, string(eventType), data)
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    var currentName string
    var currentVersion int
    var status contract.ProductStatus
    var currentDescription string

    err := s.pool.QueryRow(ctx,
        `SELECT name, version, status, description FROM product WHERE id = $1`,
        params.ProductID).Scan(&currentName, &currentVersion, &status, &currentDescription)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.ErrProductNotFound
    }
    if err != nil {
        return err
    }

    newName := ""
    if params.Name != "" {
        newName = strings.Join(strings.Fields(params.Name), " ")
        if newName == currentName &&
            params.NewCategory == nil && params.NewPrice == nil &&
            params.NewQuantity == nil && params.NewDescription == nil {
            return contract.ErrProductNameNotChanged
        }
    }

    effectiveDescription := currentDescription
    if params.NewDescription != nil {
        effectiveDescription = *params.NewDescription
    }
    fraudulent := isFraudulentDescription(effectiveDescription)

    var sets []string
    var args []any
    argIdx := 1
    if params.Name != "" {
        sets = append(sets, fmt.Sprintf("name = $%d", argIdx))
        args = append(args, newName)
        argIdx++
    }
    if params.NewCategory != nil {
        sets = append(sets, fmt.Sprintf("category = $%d", argIdx))
        args = append(args, *params.NewCategory)
        argIdx++
    }
    if params.NewPrice != nil {
        sets = append(sets, fmt.Sprintf("price = $%d", argIdx))
        args = append(args, *params.NewPrice)
        argIdx++
    }
    if params.NewQuantity != nil {
        sets = append(sets, fmt.Sprintf("quantity = $%d", argIdx))
        args = append(args, *params.NewQuantity)
        argIdx++
    }
    if params.NewDescription != nil {
        sets = append(sets, fmt.Sprintf("description = $%d", argIdx))
        args = append(args, *params.NewDescription)
        argIdx++
    }
    if fraudulent {
        sets = append(sets, `status = 'rejected'`, `rejection_reason = 'Auto'`, `approve_reason = ''`)
    } else if status == contract.ProductStatusApproved {
        sets = append(sets, `status = 'pending'`, `approve_reason = ''`)
    } else if status == contract.ProductStatusRejected {
        sets = append(sets, `status = 'pending'`, `rejection_reason = ''`)
    }
    sets = append(sets, `version = version + 1`)

    query := `UPDATE product SET ` + strings.Join(sets, `, `) +
        fmt.Sprintf(` WHERE id = $%d AND version = $%d`, argIdx, argIdx+1)
    args = append(args, params.ProductID, currentVersion)

    res, err := s.pool.Exec(ctx, query, args...)
    if err != nil {
        return err
    }

    if res.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    eventName := currentName
    if params.Name != "" {
        eventName = newName
    }
    return s.writeEvent(ctx, params.ProductID, contract.EventProductUpdated, map[string]any{"name": eventName})
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    if params.Price > 10_000_000 {
        return contract.ErrProductPriceExceeded
    }

    var oldPrice uint64
    if err := s.pool.QueryRow(ctx,
        `SELECT price FROM product WHERE id = $1`, params.ProductID).Scan(&oldPrice); err != nil {
        return err
    }

    change := 0.0
    if oldPrice > 0 {
        diff := uint64(0)
        if params.Price > oldPrice {
            diff = params.Price - oldPrice
        } else {
            diff = oldPrice - params.Price
        }
        change = float64(diff) / float64(oldPrice)
    }

    if change > 0.30 {
        if _, err := s.pool.Exec(ctx,
            `UPDATE product SET price = $1, status = $2, approve_reason = '', rejection_reason = '' WHERE id = $3`,
            params.Price, contract.ProductStatusPending, params.ProductID); err != nil {
            return err
        }
    } else if _, err := s.pool.Exec(ctx,
        `UPDATE product SET price = $1 WHERE id = $2`,
        params.Price, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductPriceChanged, map[string]any{
        "price": params.Price,
    })
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    if _, err := s.pool.Exec(ctx,
        `UPDATE product SET quantity = $1 WHERE id = $2`,
        params.Quantity, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductQuantityChanged, map[string]any{
        "quantity": params.Quantity,
    })
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductApproveReasonModerator)
    }

    var name string
    var status contract.ProductStatus
    var userID string
    var rejectionReason contract.ProductRejectionReason
    if err := s.pool.QueryRow(ctx,
        `SELECT name, status, user_id, COALESCE(rejection_reason, '') FROM product WHERE id = $1`,
        params.ProductID).Scan(&name, &status, &userID, &rejectionReason); err != nil {
        return err
    }

    if userID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if rejectionReason == contract.ProductRejectionReasonAuto {
        return contract.ErrProductCannotBeApproved
    }

    if status == contract.ProductStatusApproved {
        return contract.ErrProductAlreadyApproved
    }

    if _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1, approve_reason = $2 WHERE id = $3`,
        contract.ProductStatusApproved, reason, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductApproved, map[string]any{
        "name":           name,
        "moderator_id":   params.ModeratorID,
        "approve_reason": reason,
    })
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    var previouslyRejected bool
    if err := s.pool.QueryRow(ctx,
        `SELECT EXISTS(SELECT 1 FROM event WHERE entry_id = $1 AND event = $2)`,
        params.ProductID, contract.EventProductRejected).Scan(&previouslyRejected); err != nil {
        return err
    }

    reason := params.Reason
    if reason == "" {
        reason = string(contract.ProductRejectionReasonModerator)
    } else {
        minLen := 10
        errTooShort := contract.ErrRejectReasonTooShort
        if previouslyRejected {
            minLen = 50
            errTooShort = contract.ErrSecondRejectReasonTooShort
        }
        if utf8.RuneCountInString(reason) < minLen {
            return errTooShort
        }
    }

    var name string
    var status contract.ProductStatus
    if err := s.pool.QueryRow(ctx,
        `SELECT name, status FROM product WHERE id = $1`, params.ProductID).Scan(&name, &status); err != nil {
        return err
    }

    if status == contract.ProductStatusRejected {
        return contract.ErrProductAlreadyRejected
    }

    if _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1, rejection_reason = $2 WHERE id = $3`,
        contract.ProductStatusRejected, reason, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductRejected, map[string]any{
        "name":             name,
        "moderator_id":     params.ModeratorID,
        "rejection_reason": reason,
    })
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    var status contract.ProductStatus
    if err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`, params.ProductID).Scan(&status); err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if status == contract.ProductStatusBlocked {
        return contract.ErrProductBlocked
    }

    if _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1 WHERE id = $2`,
        contract.ProductStatusDeleted, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductDeleted, map[string]any{
        "reason": params.Reason,
    })
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1 WHERE id = $2`,
        contract.ProductStatusPending, params.ProductID)
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    var status contract.ProductStatus
    if err := s.pool.QueryRow(ctx,
        `SELECT status FROM product WHERE id = $1`, params.ProductID).Scan(&status); err != nil {
        return err
    }

    if status == contract.ProductStatusDeleted {
        return contract.ErrProductAlreadyDeleted
    }

    if _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1 WHERE id = $2`,
        contract.ProductStatusBlocked, params.ProductID); err != nil {
        return err
    }

    return s.writeEvent(ctx, params.ProductID, contract.EventProductBlocked, map[string]any{
        "reason": params.Reason,
    })
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    _, err := s.pool.Exec(ctx,
        `UPDATE product SET status = $1 WHERE id = $2`,
        contract.ProductStatusPending, params.ProductID)
    if err != nil {
        return err
    }

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    var product contract.Product
    var createdAt, updatedAt time.Time

    err := s.pool.QueryRow(ctx,
        `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), category, price, quantity, description, created_at, COALESCE(updated_at, created_at) FROM product WHERE id = $1`,
        params.ProductID).Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.RejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description, &createdAt, &updatedAt)
    if errors.Is(err, pgx.ErrNoRows) {
        return contract.Product{}, contract.ErrProductNotFound
    }
    if err != nil {
        return contract.Product{}, err
    }

    if params.IncludeTimestamps {
        product.CreatedAt = createdAt.Format(time.RFC3339)
        product.UpdatedAt = updatedAt.Format(time.RFC3339)
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status FROM product WHERE status = $1 ORDER BY created_at, id`
    var args []any = []any{contract.ProductStatusPending}
    if params.Limit > 0 {
        offset := uint64(0)
        if params.Page > 1 {
            offset = (params.Page - 1) * params.Limit
        }
        query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
        args = append(args, params.Limit, offset)
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return s.scanProducts(rows)
}

func (s *Service) scanProducts(rows pgx.Rows) ([]contract.Product, error) {
    var products []contract.Product
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    rows, err := s.pool.Query(ctx,
        `SELECT id, name, user_id, status, COALESCE(rejection_reason, '') FROM product WHERE status = $1 ORDER BY created_at, id`,
        contract.ProductStatusRejected)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.RejectionReason); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `SELECT id, name, user_id, status, COALESCE(approve_reason, ''), category, price FROM product`
    var conditions []string
    var args []any
    argIdx := 1
    if params.Status != "" {
        conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
        args = append(args, params.Status)
        argIdx++
    }
    if params.Category != "" {
        conditions = append(conditions, fmt.Sprintf("category = $%d", argIdx))
        args = append(args, params.Category)
        argIdx++
    }
    if params.PriceFrom > 0 {
        conditions = append(conditions, fmt.Sprintf("price >= $%d", argIdx))
        args = append(args, params.PriceFrom)
        argIdx++
    }
    if params.PriceTo > 0 {
        conditions = append(conditions, fmt.Sprintf("price <= $%d", argIdx))
        args = append(args, params.PriceTo)
        argIdx++
    }
    if params.CreatedFrom != "" {
        conditions = append(conditions, fmt.Sprintf("created_at::date >= $%d", argIdx))
        args = append(args, params.CreatedFrom)
        argIdx++
    }
    if params.CreatedTo != "" {
        conditions = append(conditions, fmt.Sprintf("created_at::date <= $%d", argIdx))
        args = append(args, params.CreatedTo)
        argIdx++
    }
    if len(conditions) > 0 {
        query += ` WHERE ` + strings.Join(conditions, ` AND `)
    }

    switch params.SortBy {
    case "price", "created_at":
        order := params.SortOrder
        if order != "asc" && order != "desc" {
            order = "asc"
        }
        query += fmt.Sprintf(` ORDER BY %s %s, id`, params.SortBy, order)
    default:
        query += ` ORDER BY created_at, id`
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []contract.Product
    for rows.Next() {
        var product contract.Product
        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.ApproveReason, &product.Category, &product.Price); err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    return products, rows.Err()
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    condition := `name ILIKE '%' || $1 || '%'`
    switch params.SearchIn {
    case "description":
        condition = `description ILIKE '%' || $1 || '%'`
    case "all":
        condition = `(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
    }

    query := fmt.Sprintf(`SELECT id, name, user_id, status FROM product WHERE %s ORDER BY created_at, id`, condition)

    rows, err := s.pool.Query(ctx, query, params.Query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    return s.scanProducts(rows)
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    if _, err := uuid.Parse(params.ProductID); err != nil {
        return nil, contract.ErrInvalidProductID
    }

    query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
    var args []any = []any{params.ProductID}
    if params.EventType != "" {
        query += fmt.Sprintf(` AND event = $%d`, len(args)+1)
        args = append(args, string(params.EventType))
    }
    if params.DateFrom != "" {
        query += fmt.Sprintf(` AND created_at::date >= $%d`, len(args)+1)
        args = append(args, params.DateFrom)
    }
    if params.DateTo != "" {
        query += fmt.Sprintf(` AND created_at::date <= $%d`, len(args)+1)
        args = append(args, params.DateTo)
    }
    query += ` ORDER BY created_at, id`

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []contract.ProductHistoryRow
    for rows.Next() {
        var row contract.ProductHistoryRow
        var id, event string
        var payload []byte
        if err := rows.Scan(&id, &event, &payload); err != nil {
            return nil, err
        }

        row.ID = id
        row.Event = contract.ProductEvent(event)
        if row.Event == contract.EventProductPriceChanged || row.Event == contract.EventProductQuantityChanged {
            row.ID = ""
        }

        var data struct {
            Name            string `json:"name"`
            ModeratorID     string `json:"moderator_id"`
            ApproveReason   string `json:"approve_reason"`
            RejectionReason string `json:"rejection_reason"`
            Price           uint64 `json:"price"`
            Quantity        uint64 `json:"quantity"`
            Reason          string `json:"reason"`
        }
        if err := json.Unmarshal(payload, &data); err != nil {
            return nil, err
        }

        row.Name = data.Name
        row.ModeratorID = data.ModeratorID
        row.ApproveReason = contract.ProductApproveReason(data.ApproveReason)
        row.RejectionReason = contract.ProductRejectionReason(data.RejectionReason)
        row.Price = data.Price
        row.Quantity = data.Quantity
        row.Reason = data.Reason
        result = append(result, row)
    }

    return result, rows.Err()
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    var stats contract.ModerationStats
    stats.PeriodStart = params.DateFrom
    stats.PeriodEnd = params.DateTo

    if err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE created_at::date BETWEEN $1::date AND $2::date`,
        params.DateFrom, params.DateTo).Scan(&stats.TotalCreated); err != nil {
        return contract.ModerationStats{}, err
    }

    if err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE created_at::date BETWEEN $1::date AND $2::date AND status = $3`,
        params.DateFrom, params.DateTo, contract.ProductStatusApproved).Scan(&stats.TotalApproved); err != nil {
        return contract.ModerationStats{}, err
    }

    if err := s.pool.QueryRow(ctx,
        `SELECT COUNT(*) FROM product WHERE created_at::date BETWEEN $1::date AND $2::date AND status = $3`,
        params.DateFrom, params.DateTo, contract.ProductStatusRejected).Scan(&stats.TotalRejected); err != nil {
        return contract.ModerationStats{}, err
    }

    rows, err := s.pool.Query(ctx,
        `SELECT payload->>'moderator_id' AS moderator_id,
                COUNT(*) FILTER (WHERE event = $1) AS approved,
                COUNT(*) FILTER (WHERE event = $2) AS rejected
         FROM event
         WHERE event IN ($1, $2) AND created_at::date BETWEEN $3::date AND $4::date
         GROUP BY payload->>'moderator_id'`,
        contract.EventProductApproved, contract.EventProductRejected, params.DateFrom, params.DateTo)
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    for rows.Next() {
        var stat contract.ModeratorStat
        if err := rows.Scan(&stat.ModeratorID, &stat.TotalApproved, &stat.TotalRejected); err != nil {
            return contract.ModerationStats{}, err
        }

        stats.ByModerator = append(stats.ByModerator, stat)
    }
    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    return stats, nil
}
