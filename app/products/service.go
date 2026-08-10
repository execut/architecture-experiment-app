package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "time"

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
    pool, err := newDBConnection(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Service{pool: pool}, nil
}

func newDBConnection(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
    const attempts = 20
    const delay = 500 * time.Millisecond

    var err error
    for attempt := 0; attempt < attempts; attempt++ {
        var pool *pgxpool.Pool
        pool, err = pgxpool.New(ctx, databaseURL)
        if err == nil {
            err = pool.Ping(ctx)
            if err == nil {
                return pool, nil
            }

            pool.Close()
        }

        select {
        case <-ctx.Done():
            return nil, ctx.Err()
        case <-time.After(delay):
        }
    }

    if err == nil {
        err = errors.New("could not connect to database")
    }

    return nil, err
}

func (s *Service) CreateProduct(ctx context.Context, params contract.CreateProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    parsedUserID, err := parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    if strings.TrimSpace(params.Name) == "" {
        return contract.ErrProductNameRequired
    }

    if params.RequirePriceQuantity {
        if params.Price == 0 {
            return contract.ErrProductPriceRequired
        }
        if params.Quantity == 0 {
            return contract.ErrProductQuantityRequired
        }
    }

    if params.Price > 10000000 {
        return contract.ErrProductPriceExceeded
    }

    if len([]rune(NormalizeName(params.Name))) > 200 {
        return contract.ErrProductNameTooLong
    }

    if params.IdempotencyKey != "" {
        var exists bool
        err = s.pool.QueryRow(ctx, `
            SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)
        `, params.IdempotencyKey).Scan(&exists)
        if err != nil {
            return err
        }
        if exists {
            return nil
        }
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    name := NormalizeName(params.Name)

    autoApprove := isAutoApprovable(name) && params.Price <= 5000
    autoReject := descriptionIsFraudulent(params.Description)

    status := string(contract.ProductStatusPending)
    var approveReason *string
    var rejectionReason *string
    if autoReject {
        status = string(contract.ProductStatusRejected)
        reason := string(contract.ProductRejectionReasonAuto)
        rejectionReason = &reason
    } else if autoApprove {
        status = string(contract.ProductStatusApproved)
        reason := string(contract.ProductApproveReasonAuto)
        approveReason = &reason
    }

    var idempotencyKey any
    if params.IdempotencyKey != "" {
        idempotencyKey = params.IdempotencyKey
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, low_stock_threshold, description, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
    `, parsedProductID, name, parsedUserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.LowStockThreshold, params.Description, idempotencyKey)
    if err != nil {
        return mapCreateProductError(err)
    }

    createdPayload, err := json.Marshal(map[string]string{"name": name})
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductCreated, string(createdPayload))
    if err != nil {
        return err
    }

    if autoReject {
        rejectedPayload, err := json.Marshal(map[string]string{
            "name":             name,
            "rejection_reason": string(contract.ProductRejectionReasonAuto),
        })
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload, created_at)
            VALUES ($1, $2, $3, $4::jsonb, NOW() + interval '1 microsecond')
        `, uuid.NewString(), parsedProductID, contract.EventProductRejected, string(rejectedPayload))
        if err != nil {
            return err
        }
    }

    if autoApprove && !autoReject {
        autoPayload, err := json.Marshal(map[string]string{
            "name":           name,
            "approve_reason": string(contract.ProductApproveReasonAuto),
        })
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload, created_at)
            VALUES ($1, $2, $3, $4::jsonb, NOW() + interval '1 microsecond')
        `, uuid.NewString(), parsedProductID, contract.EventProductAutoApproved, string(autoPayload))
        if err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func descriptionIsFraudulent(description string) bool {
    lower := strings.ToLower(description)
    return strings.Contains(lower, "бесплатно") || strings.Contains(lower, "гарантия 100%")
}

func isAutoApprovable(name string) bool {
    return name == "Кот" || name == "Собака"
}

func NormalizeName(name string) string {
    return strings.Join(strings.Fields(name), " ")
}

func (s *Service) UpdateProduct(ctx context.Context, params contract.UpdateProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var existingName string
    var existingStatus string
    var existingVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT name, status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&existingName, &existingStatus, &existingVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    newName := NormalizeName(params.Name)

    hasOtherChanges := params.NewPrice != nil || params.NewQuantity != nil || params.NewCategory != nil || params.NewDescription != nil

    nameChanged := false
    if params.Name != "" {
        if existingName == newName {
            if !hasOtherChanges {
                return contract.ErrProductNameNotChanged
            }
        } else {
            nameChanged = true
        }
    }

    if params.NewPrice != nil && *params.NewPrice > 10000000 {
        return contract.ErrProductPriceExceeded
    }

    autoReject := params.NewDescription != nil && descriptionIsFraudulent(*params.NewDescription)

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    sets := make([]string, 0)
    args := make([]any, 0)

    statusToSet := ""
    setApproveNull := false
    setRejectionAuto := false
    setRejectionNull := false

    if nameChanged {
        sets = append(sets, fmt.Sprintf("name = $%d", len(args)+1))
        args = append(args, newName)

        if existingStatus == string(contract.ProductStatusApproved) || existingStatus == string(contract.ProductStatusRejected) {
            statusToSet = string(contract.ProductStatusPending)
            setApproveNull = true
            setRejectionNull = true
        }
    }

    if autoReject {
        statusToSet = string(contract.ProductStatusRejected)
        setApproveNull = true
        setRejectionAuto = true
        setRejectionNull = false
    }

    priceChanged := false
    if params.NewPrice != nil {
        priceChanged = true
        sets = append(sets, fmt.Sprintf("price = $%d", len(args)+1))
        args = append(args, *params.NewPrice)
    }

    quantityChanged := false
    if params.NewQuantity != nil {
        quantityChanged = true
        sets = append(sets, fmt.Sprintf("quantity = $%d", len(args)+1))
        args = append(args, *params.NewQuantity)
    }

    if params.NewCategory != nil {
        sets = append(sets, fmt.Sprintf("category = $%d", len(args)+1))
        args = append(args, *params.NewCategory)
    }

    if params.NewDescription != nil {
        sets = append(sets, fmt.Sprintf("description = $%d", len(args)+1))
        args = append(args, *params.NewDescription)
    }

    if statusToSet != "" {
        sets = append(sets, fmt.Sprintf("status = $%d", len(args)+1))
        args = append(args, statusToSet)
    }
    if setRejectionAuto {
        sets = append(sets, fmt.Sprintf("rejection_reason = $%d", len(args)+1))
        args = append(args, string(contract.ProductRejectionReasonAuto))
    } else if setRejectionNull {
        sets = append(sets, "rejection_reason = NULL")
    }
    if setApproveNull {
        sets = append(sets, "approve_reason = NULL")
    }

    sets = append(sets, "version = version + 1")

    whereID := fmt.Sprintf("id = $%d", len(args)+1)
    args = append(args, parsedProductID)
    whereVersion := fmt.Sprintf("version = $%d", len(args)+1)
    args = append(args, existingVersion)

    updateStmt := "UPDATE product SET " + strings.Join(sets, ", ") + " WHERE " + whereID + " AND " + whereVersion

    tag, err := tx.Exec(ctx, updateStmt, args...)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if nameChanged {
        updatedPayload, err := json.Marshal(map[string]string{"name": newName})
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4::jsonb)
        `, uuid.NewString(), parsedProductID, contract.EventProductUpdated, string(updatedPayload))
        if err != nil {
            return err
        }
    }

    if priceChanged {
        payload, err := json.Marshal(map[string]uint64{"price": *params.NewPrice})
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4::jsonb)
        `, uuid.NewString(), parsedProductID, contract.EventProductPriceChanged, string(payload))
        if err != nil {
            return err
        }
    }

    if quantityChanged {
        payload, err := json.Marshal(map[string]uint64{"quantity": *params.NewQuantity})
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4::jsonb)
        `, uuid.NewString(), parsedProductID, contract.EventProductQuantityChanged, string(payload))
        if err != nil {
            return err
        }
    }

    if autoReject {
        rejectedPayload, err := json.Marshal(map[string]string{
            "name":             newName,
            "rejection_reason": string(contract.ProductRejectionReasonAuto),
        })
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            INSERT INTO event (id, entry_id, event, payload)
            VALUES ($1, $2, $3, $4::jsonb)
        `, uuid.NewString(), parsedProductID, contract.EventProductRejected, string(rejectedPayload))
        if err != nil {
            return err
        }
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) UpdateProductPrice(ctx context.Context, params contract.UpdateProductPrice) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    if params.Price > 10000000 {
        return contract.ErrProductPriceExceeded
    }

    var currentPrice uint64
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT price, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentPrice, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    resetToPending := false
    if currentPrice > 0 {
        var changeRatio float64
        if params.Price > currentPrice {
            changeRatio = float64(params.Price-currentPrice) / float64(currentPrice)
        } else if params.Price < currentPrice {
            changeRatio = float64(currentPrice-params.Price) / float64(currentPrice)
        }
        if changeRatio > 0.30 {
            resetToPending = true
        }
    }

    updateStmt := `
        UPDATE product
        SET price = $1, version = version + 1
        WHERE id = $2 AND version = $3
    `
    updateArgs := []any{params.Price, parsedProductID, currentVersion}
    if resetToPending {
        updateStmt = `
            UPDATE product
            SET price = $1, status = $2, approve_reason = NULL, rejection_reason = NULL, version = version + 1
            WHERE id = $3 AND version = $4
        `
        updateArgs = []any{params.Price, string(contract.ProductStatusPending), parsedProductID, currentVersion}
    }

    tag, err := tx.Exec(ctx, updateStmt, updateArgs...)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload, err := json.Marshal(map[string]uint64{"price": params.Price})
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductPriceChanged, string(payload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) UpdateProductQuantity(ctx context.Context, params contract.UpdateProductQuantity) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentQuantity uint64
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT quantity, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentQuantity, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET quantity = $1, version = version + 1
        WHERE id = $2 AND version = $3
    `, params.Quantity, parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    payload, err := json.Marshal(map[string]uint64{"quantity": params.Quantity})
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductQuantityChanged, string(payload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) ApproveProduct(ctx context.Context, params contract.ApproveProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.ModeratorID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentName string
    var currentUserID string
    var currentStatus string
    var currentRejectionReason *string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT name, user_id::text, status, rejection_reason, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentName, &currentUserID, &currentStatus, &currentRejectionReason, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentUserID == params.ModeratorID {
        return contract.ErrSelfModeration
    }

    if currentRejectionReason != nil && *currentRejectionReason == string(contract.ProductRejectionReasonAuto) {
        return contract.ErrProductCannotBeApproved
    }

    if currentStatus == string(contract.ProductStatusApproved) {
        return contract.ErrProductAlreadyApproved
    }

    approveReason := params.Reason
    if approveReason == "" {
        approveReason = string(contract.ProductApproveReasonModerator)
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, approve_reason = $2, rejection_reason = NULL, version = version + 1
        WHERE id = $3 AND version = $4
    `, string(contract.ProductStatusApproved), approveReason, parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    approvedPayload, err := json.Marshal(map[string]string{
        "name":           currentName,
        "moderator_id":   params.ModeratorID,
        "approve_reason": approveReason,
    })
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductApproved, string(approvedPayload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) RejectProduct(ctx context.Context, params contract.RejectProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.ModeratorID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    if params.Reason != "" {
        var rejectCount uint64
        err = s.pool.QueryRow(ctx, `
            SELECT COUNT(*)
            FROM event
            WHERE entry_id = $1 AND event = $2
        `, parsedProductID, string(contract.EventProductRejected)).Scan(&rejectCount)
        if err != nil {
            return err
        }

        minLength := 10
        tooShortErr := contract.ErrRejectReasonTooShort
        if rejectCount > 0 {
            minLength = 50
            tooShortErr = contract.ErrSecondRejectReasonTooShort
        }

        if len([]rune(NormalizeName(params.Reason))) < minLength {
            return tooShortErr
        }
    }

    var currentName string
    var currentStatus string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT name, status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentName, &currentStatus, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentStatus == string(contract.ProductStatusRejected) {
        return contract.ErrProductAlreadyRejected
    }

    rejectionReason := params.Reason
    if rejectionReason == "" {
        rejectionReason = string(contract.ProductRejectionReasonModerator)
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, rejection_reason = $2, approve_reason = NULL, version = version + 1
        WHERE id = $3 AND version = $4
    `, string(contract.ProductStatusRejected), rejectionReason, parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    rejectedPayload, err := json.Marshal(map[string]string{
        "name":             currentName,
        "moderator_id":     params.ModeratorID,
        "rejection_reason": rejectionReason,
    })
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductRejected, string(rejectedPayload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) DeleteProduct(ctx context.Context, params contract.DeleteProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentName string
    var currentStatus string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT name, status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentName, &currentStatus, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentStatus == string(contract.ProductStatusDeleted) {
        return contract.ErrProductAlreadyDeleted
    }

    if currentStatus == string(contract.ProductStatusBlocked) {
        return contract.ErrProductBlocked
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NOW(), version = version + 1
        WHERE id = $2 AND version = $3
    `, string(contract.ProductStatusDeleted), parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    deletedPayload, err := json.Marshal(map[string]string{
        "name":   currentName,
        "reason": params.Reason,
    })
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductDeleted, string(deletedPayload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) RestoreProduct(ctx context.Context, params contract.RestoreProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.UserID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentStatus string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentStatus, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentStatus != string(contract.ProductStatusDeleted) {
        return contract.ErrProductNotDeleted
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, deleted_at = NULL, version = version + 1
        WHERE id = $2 AND version = $3
    `, string(contract.ProductStatusPending), parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) BlockProduct(ctx context.Context, params contract.BlockProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.ModeratorID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentName string
    var currentStatus string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT name, status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentName, &currentStatus, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentStatus == string(contract.ProductStatusDeleted) {
        return contract.ErrProductNotDeleted
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NOW(), version = version + 1
        WHERE id = $2 AND version = $3
    `, string(contract.ProductStatusBlocked), parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    blockedPayload, err := json.Marshal(map[string]string{
        "name":   currentName,
        "reason": params.Reason,
    })
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4::jsonb)
    `, uuid.NewString(), parsedProductID, contract.EventProductBlocked, string(blockedPayload))
    if err != nil {
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) UnblockProduct(ctx context.Context, params contract.UnblockProduct) error {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return err
    }

    _, err = parseUUID(params.ModeratorID, contract.ErrInvalidUserID)
    if err != nil {
        return err
    }

    var currentStatus string
    var currentVersion int
    err = s.pool.QueryRow(ctx, `
        SELECT status, version
        FROM product
        WHERE id = $1
    `, parsedProductID).Scan(&currentStatus, &currentVersion)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return contract.ErrProductNotFound
        }

        return err
    }

    if currentStatus != string(contract.ProductStatusBlocked) {
        return contract.ErrProductNotBlocked
    }

    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return err
    }

    committed := false
    defer func() {
        if !committed {
            _ = tx.Rollback(ctx)
        }
    }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET status = $1, blocked_at = NULL, version = version + 1
        WHERE id = $2 AND version = $3
    `, string(contract.ProductStatusPending), parsedProductID, currentVersion)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return contract.ErrProductAlreadyChanged
    }

    if err := tx.Commit(ctx); err != nil {
        return err
    }

    committed = true

    return nil
}

func (s *Service) GetProduct(ctx context.Context, params contract.GetProduct) (contract.Product, error) {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return contract.Product{}, err
    }

    product := contract.Product{}
    var status string
    var approveReason, rejectionReason *string

    if params.IncludeTimestamps {
        var createdAt time.Time
        var updatedAt *time.Time
        err = s.pool.QueryRow(ctx, `
            SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason, category, price, quantity, description, created_at, updated_at
            FROM product
            WHERE id = $1
        `, parsedProductID).Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description, &createdAt, &updatedAt)
        if err != nil {
            if errors.Is(err, pgx.ErrNoRows) {
                return contract.Product{}, contract.ErrProductNotFound
            }

            return contract.Product{}, err
        }

        product.CreatedAt = createdAt.Format(time.RFC3339)
        if updatedAt != nil {
            product.UpdatedAt = updatedAt.Format(time.RFC3339)
        } else {
            product.UpdatedAt = product.CreatedAt
        }
    } else {
        err = s.pool.QueryRow(ctx, `
            SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason, category, price, quantity, description
            FROM product
            WHERE id = $1
        `, parsedProductID).Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason, &product.Category, &product.Price, &product.Quantity, &product.Description)
        if err != nil {
            if errors.Is(err, pgx.ErrNoRows) {
                return contract.Product{}, contract.ErrProductNotFound
            }

            return contract.Product{}, err
        }
    }

    product.Status = contract.ProductStatus(status)
    if approveReason != nil {
        product.ApproveReason = contract.ProductApproveReason(*approveReason)
    }
    if rejectionReason != nil {
        product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
    }

    return product, nil
}

func (s *Service) PendingProducts(ctx context.Context, params contract.PendingProducts) ([]contract.Product, error) {
    query := `
        SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason
        FROM product
        WHERE status = $1
        ORDER BY created_at
    `
    args := []any{string(contract.ProductStatusPending)}

    if params.Limit > 0 {
        query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
        args = append(args, params.Limit)
        if params.Page > 0 {
            query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
            args = append(args, (params.Page-1)*params.Limit)
        }
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        product := contract.Product{}
        var status string
        var approveReason, rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product.Status = contract.ProductStatus(status)
        if approveReason != nil {
            product.ApproveReason = contract.ProductApproveReason(*approveReason)
        }
        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) RejectedProducts(ctx context.Context, params contract.RejectedProducts) ([]contract.Product, error) {
    rows, err := s.pool.Query(ctx, `
        SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason
        FROM product
        WHERE status = $1
        ORDER BY created_at
    `, string(contract.ProductStatusRejected))
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        product := contract.Product{}
        var status string
        var approveReason, rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product.Status = contract.ProductStatus(status)
        if approveReason != nil {
            product.ApproveReason = contract.ProductApproveReason(*approveReason)
        }
        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ListProducts(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
    query := `
        SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason, category, price
        FROM product
    `
    conditions := make([]string, 0)
    args := make([]any, 0)

    if params.Status != "" {
        conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)+1))
        args = append(args, string(params.Status))
    }

    if params.Category != "" {
        conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)+1))
        args = append(args, params.Category)
    }

    if params.PriceFrom > 0 {
        conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)+1))
        args = append(args, params.PriceFrom)
    }

    if params.PriceTo > 0 {
        conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)+1))
        args = append(args, params.PriceTo)
    }

    if params.CreatedFrom != "" {
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", len(args)+1))
        args = append(args, params.CreatedFrom)
    }

    if params.CreatedTo != "" {
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date", len(args)+1))
        args = append(args, params.CreatedTo)
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }

    if params.SortBy == "price" {
        order := "ASC"
        if strings.EqualFold(params.SortOrder, "desc") {
            order = "DESC"
        }
        query += " ORDER BY price " + order
    } else {
        order := "ASC"
        if strings.EqualFold(params.SortOrder, "desc") {
            order = "DESC"
        }
        query += " ORDER BY created_at " + order
    }

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        product := contract.Product{}
        var status string
        var approveReason, rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason, &product.Category, &product.Price); err != nil {
            return nil, err
        }

        product.Status = contract.ProductStatus(status)
        if approveReason != nil {
            product.ApproveReason = contract.ProductApproveReason(*approveReason)
        }
        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) SearchProducts(ctx context.Context, params contract.SearchProducts) ([]contract.Product, error) {
    query := `
        SELECT id::text, name, user_id::text, status, approve_reason, rejection_reason
        FROM product
    `
    conditions := make([]string, 0)
    args := make([]any, 0)

    if params.Query != "" {
        searchField := "name"
        switch params.SearchIn {
        case "description":
            searchField = "description"
        case "all":
            searchField = "(name || ' ' || description)"
        default:
            searchField = "name"
        }
        conditions = append(conditions, fmt.Sprintf("%s ILIKE $%d", searchField, len(args)+1))
        args = append(args, "%"+params.Query+"%")
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }
    query += " ORDER BY created_at"

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := make([]contract.Product, 0)
    for rows.Next() {
        product := contract.Product{}
        var status string
        var approveReason, rejectionReason *string

        if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &status, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product.Status = contract.ProductStatus(status)
        if approveReason != nil {
            product.ApproveReason = contract.ProductApproveReason(*approveReason)
        }
        if rejectionReason != nil {
            product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (s *Service) ProductHistory(ctx context.Context, params contract.ProductHistory) ([]contract.ProductHistoryRow, error) {
    parsedProductID, err := parseUUID(params.ProductID, contract.ErrInvalidProductID)
    if err != nil {
        return nil, err
    }

    query := `
        SELECT id::text, event, payload
        FROM event
        WHERE entry_id = $1
    `
    args := []any{parsedProductID}

    if params.EventType != "" {
        query += fmt.Sprintf(" AND event = $%d", len(args)+1)
        args = append(args, string(params.EventType))
    }

    if params.DateFrom != "" {
        query += fmt.Sprintf(" AND created_at >= $%d::date", len(args)+1)
        args = append(args, params.DateFrom)
    }

    if params.DateTo != "" {
        query += fmt.Sprintf(" AND created_at <= $%d::date", len(args)+1)
        args = append(args, params.DateTo)
    }

    query += " ORDER BY created_at"

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := make([]contract.ProductHistoryRow, 0)
    for rows.Next() {
        row := contract.ProductHistoryRow{}
        var eventID string
        var payload []byte

        if err := rows.Scan(&eventID, &row.Event, &payload); err != nil {
            return nil, err
        }

        var payloadData map[string]any
        if err := json.Unmarshal(payload, &payloadData); err != nil {
            return nil, err
        }

        if name, ok := payloadData["name"].(string); ok {
            row.Name = name
            row.ID = eventID
        }
        if moderatorID, ok := payloadData["moderator_id"].(string); ok {
            row.ModeratorID = moderatorID
        }
        if approveReason, ok := payloadData["approve_reason"].(string); ok {
            row.ApproveReason = contract.ProductApproveReason(approveReason)
        }
        if rejectionReason, ok := payloadData["rejection_reason"].(string); ok {
            row.RejectionReason = contract.ProductRejectionReason(rejectionReason)
        }
        if quantity, ok := payloadData["quantity"].(float64); ok {
            row.Quantity = uint64(quantity)
        }
        if price, ok := payloadData["price"].(float64); ok {
            row.Price = uint64(price)
        }
        if reason, ok := payloadData["reason"].(string); ok {
            row.Reason = reason
        }

        history = append(history, row)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func (s *Service) ModerationStatistics(ctx context.Context, params contract.ModerationStatistics) (contract.ModerationStats, error) {
    stats := contract.ModerationStats{
        PeriodStart: params.DateFrom,
        PeriodEnd:   params.DateTo,
    }

    query := `
        SELECT event, COUNT(*)
        FROM event
    `
    conditions := make([]string, 0)
    args := make([]any, 0)

    if params.DateFrom != "" {
        conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", len(args)+1))
        args = append(args, params.DateFrom)
    }
    if params.DateTo != "" {
        conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date", len(args)+1))
        args = append(args, params.DateTo)
    }

    if len(conditions) > 0 {
        query += " WHERE " + strings.Join(conditions, " AND ")
    }
    query += " GROUP BY event"

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return contract.ModerationStats{}, err
    }
    defer rows.Close()

    for rows.Next() {
        var event string
        var count uint64
        if err := rows.Scan(&event, &count); err != nil {
            return contract.ModerationStats{}, err
        }

        switch contract.ProductEvent(event) {
        case contract.EventProductCreated:
            stats.TotalCreated += count
        case contract.EventProductApproved, contract.EventProductAutoApproved:
            stats.TotalApproved += count
        case contract.EventProductRejected:
            stats.TotalRejected += count
        }
    }

    if err := rows.Err(); err != nil {
        return contract.ModerationStats{}, err
    }

    byModerator, err := s.moderationByModerator(ctx, params)
    if err != nil {
        return contract.ModerationStats{}, err
    }
    stats.ByModerator = byModerator

    return stats, nil
}

func (s *Service) moderationByModerator(ctx context.Context, params contract.ModerationStatistics) ([]contract.ModeratorStat, error) {
    query := `
        SELECT payload->>'moderator_id' AS moderator_id, event, COUNT(*)
        FROM event
        WHERE event IN ('product_approved', 'product_rejected')
          AND payload->>'moderator_id' IS NOT NULL
    `
    args := make([]any, 0)

    if params.DateFrom != "" {
        query += fmt.Sprintf(" AND created_at >= $%d::date", len(args)+1)
        args = append(args, params.DateFrom)
    }
    if params.DateTo != "" {
        query += fmt.Sprintf(" AND created_at <= $%d::date", len(args)+1)
        args = append(args, params.DateTo)
    }

    query += " GROUP BY payload->>'moderator_id', event"

    rows, err := s.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    byModerator := make(map[string]*contract.ModeratorStat)
    for rows.Next() {
        var moderatorID string
        var event string
        var count uint64
        if err := rows.Scan(&moderatorID, &event, &count); err != nil {
            return nil, err
        }

        stat, ok := byModerator[moderatorID]
        if !ok {
            stat = &contract.ModeratorStat{ModeratorID: moderatorID}
            byModerator[moderatorID] = stat
        }

        switch contract.ProductEvent(event) {
        case contract.EventProductApproved:
            stat.TotalApproved += count
        case contract.EventProductRejected:
            stat.TotalRejected += count
        }
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    result := make([]contract.ModeratorStat, 0, len(byModerator))
    for _, stat := range byModerator {
        result = append(result, *stat)
    }

    return result, nil
}

func parseUUID(value string, err error) (string, error) {
    parsed, parseErr := uuid.Parse(value)
    if parseErr != nil {
        return "", err
    }

    return parsed.String(), nil
}

func mapCreateProductError(err error) error {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" {
        return contract.ErrProductAlreadyExists
    }

    return err
}
