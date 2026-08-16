package products

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"

    "architecture-bricks/app/products/domain"
    pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
    pkgversion "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
    pool *pgxpool.Pool
}

func NewRepository(ctx context.Context, databaseURL string) (*Repository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &Repository{pool: pool}, nil
}

func (r *Repository) Save(ctx context.Context, product *domain.Product) error {
    for _, event := range product.EventList() {
        switch pl := event.Payload().(type) {
        case domain.ProductCreated:
            if err := r.saveCreated(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductUpdated:
            if err := r.saveUpdated(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductApproved:
            if err := r.saveApproved(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductRejected:
            if err := r.saveRejected(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductAutoApproved:
            if err := r.saveAutoApproved(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductDeleted:
            if err := r.saveDeleted(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductRestored:
            if err := r.saveRestored(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductPriceChanged:
            if err := r.savePriceChanged(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductQuantityChanged:
            if err := r.saveQuantityChanged(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductBlocked:
            if err := r.saveBlocked(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        case domain.ProductUnblocked:
            if err := r.saveUnblocked(ctx, pl, event.Version().Value()); err != nil {
                return err
            }
        }
    }

    product.CleanEventList()

    return nil
}

func (r *Repository) saveUpdated(ctx context.Context, event domain.ProductUpdated, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, name = $1, category = $2, price = $3, quantity = $4, description = $5,
            status = 'pending', approve_reason = NULL, rejection_reason = NULL
        WHERE id = $6 AND version = $7`,
        event.Name.Value(), event.Category.Value(), event.Price.Value(), event.Quantity.Value(), event.Description.Value(),
        event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_updated",
        map[string]interface{}{
            "id":          event.ID.Value(),
            "name":        event.Name.Value(),
            "category":    event.Category.Value(),
            "price":       event.Price.Value(),
            "quantity":    event.Quantity.Value(),
            "description": event.Description.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveApproved(ctx context.Context, event domain.ProductApproved, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'approved', approve_reason = $1
        WHERE id = $2 AND version = $3`,
        string(event.ApproveReason), event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_approved",
        map[string]interface{}{
            "id":             event.ID.Value(),
            "moderator_id":   event.ModeratorID,
            "name":           event.Name.Value(),
            "approve_reason": string(event.ApproveReason),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveRejected(ctx context.Context, event domain.ProductRejected, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'rejected', rejection_reason = $1
        WHERE id = $2 AND version = $3`,
        string(event.RejectionReason), event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_rejected",
        map[string]interface{}{
            "id":               event.ID.Value(),
            "moderator_id":     event.ModeratorID,
            "name":             event.Name.Value(),
            "rejection_reason": string(event.RejectionReason),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveAutoApproved(ctx context.Context, event domain.ProductAutoApproved, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'approved', approve_reason = $1
        WHERE id = $2 AND version = $3`,
        string(event.ApproveReason), event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_auto_approved",
        map[string]interface{}{
            "id":             event.ID.Value(),
            "name":           event.Name.Value(),
            "approve_reason": string(event.ApproveReason),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveDeleted(ctx context.Context, event domain.ProductDeleted, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'deleted', deleted_at = NOW()
        WHERE id = $1 AND version = $2`,
        event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_deleted",
        map[string]interface{}{
            "id":     event.ID.Value(),
            "reason": event.Reason,
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveRestored(ctx context.Context, event domain.ProductRestored, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'pending', deleted_at = NULL
        WHERE id = $1 AND version = $2`,
        event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_restored",
        map[string]interface{}{
            "id": event.ID.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) savePriceChanged(ctx context.Context, event domain.ProductPriceChanged, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    var tag pgconn.CommandTag
    if event.ResetModeration {
        tag, err = tx.Exec(ctx, `
            UPDATE product
            SET version = version + 1, price = $1, status = 'pending', approve_reason = NULL, rejection_reason = NULL
            WHERE id = $2 AND version = $3`,
            event.Price.Value(), event.ID.Value(), version-1,
        )
    } else {
        tag, err = tx.Exec(ctx, `
            UPDATE product
            SET version = version + 1, price = $1
            WHERE id = $2 AND version = $3`,
            event.Price.Value(), event.ID.Value(), version-1,
        )
    }
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_price_changed",
        map[string]interface{}{
            "id":    event.ID.Value(),
            "price": event.Price.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveQuantityChanged(ctx context.Context, event domain.ProductQuantityChanged, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, quantity = $1
        WHERE id = $2 AND version = $3`,
        event.Quantity.Value(), event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_quantity_changed",
        map[string]interface{}{
            "id":       event.ID.Value(),
            "quantity": event.Quantity.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveBlocked(ctx context.Context, event domain.ProductBlocked, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'blocked', blocked_at = NOW()
        WHERE id = $1 AND version = $2`,
        event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_blocked",
        map[string]interface{}{
            "id":     event.ID.Value(),
            "reason": event.Reason,
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveUnblocked(ctx context.Context, event domain.ProductUnblocked, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    tag, err := tx.Exec(ctx, `
        UPDATE product
        SET version = version + 1, status = 'pending', blocked_at = NULL
        WHERE id = $1 AND version = $2`,
        event.ID.Value(), version-1,
    )
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return domain.ErrProductAlreadyChanged
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_unblocked",
        map[string]interface{}{
            "id": event.ID.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) saveCreated(ctx context.Context, event domain.ProductCreated, version int) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() { _ = tx.Rollback(ctx) }()

    if _, err := tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, category, price, quantity, description, idempotency_key, version)
        VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9)`,
        event.ID.Value(), event.Name.Value(), event.UserID.Value(), event.Category.Value(), event.Price.Value(), event.Quantity.Value(), event.Description.Value(), event.IdempotencyKey, version,
    ); err != nil {
        if isAlreadyExists(err) {
            if event.IdempotencyKey != "" {
                return nil
            }

            return domain.ErrProductAlreadyExists
        }

        return err
    }

    if _, err := tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload)
        VALUES ($1, $2, $3, $4)`,
        uuid.New(), event.ID.Value(), "product_created",
        map[string]interface{}{
            "id":          event.ID.Value(),
            "user_id":     event.UserID.Value(),
            "name":        event.Name.Value(),
            "category":    event.Category.Value(),
            "price":       event.Price.Value(),
            "quantity":    event.Quantity.Value(),
            "description": event.Description.Value(),
        },
    ); err != nil {
        return err
    }

    return tx.Commit(ctx)
}

func (r *Repository) Load(ctx context.Context, id domain.ProductID) (*domain.Product, error) {
    var name, userID, category, description, status, approveReason, rejectionReason, createdAt, updatedAt string
    var price, quantity uint64
    var version int

    err := r.pool.QueryRow(ctx, `
        SELECT name, user_id, category, price, quantity, description, version, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at, created_at)::text
        FROM product
        WHERE id = $1`,
        id.Value(),
    ).Scan(&name, &userID, &category, &price, &quantity, &description, &version, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt)
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, domain.ErrProductNotFound
    }
    if err != nil {
        return nil, err
    }

    versionVO, err := pkgversion.NewVersion(version)
    if err != nil {
        return nil, err
    }

    userIDVO, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    nameVO, err := domain.NewProductName(name)
    if err != nil {
        return nil, err
    }

    product := domain.NewProduct(id)
    product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductCreated{
        ID:          id,
        UserID:      userIDVO,
        Name:        nameVO,
        Category:    domain.NewProductCategory(category),
        Price:       domain.NewProductPrice(price),
        Quantity:    domain.NewProductQuantity(quantity),
        Description: domain.NewProductDescription(description),
        IdempotencyKey: "",
    }))
    if domain.ProductStatus(status) == domain.ProductStatusApproved {
        product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductApproved{
            ID:            id,
            ApproveReason: domain.ProductApproveReason(approveReason),
        }))
    }
    if domain.ProductStatus(status) == domain.ProductStatusRejected {
        product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductRejected{
            ID:              id,
            RejectionReason: domain.ProductRejectionReason(rejectionReason),
        }))
    }
    if domain.ProductStatus(status) == domain.ProductStatusDeleted {
        product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductDeleted{
            ID: id,
        }))
    }
    if domain.ProductStatus(status) == domain.ProductStatusBlocked {
        product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductBlocked{
            ID: id,
        }))
    }
    product.CleanEventList()

    product.SetTimestamps(createdAt, updatedAt)

    return product, nil
}

func (r *Repository) History(ctx context.Context, id domain.ProductID, eventType, dateFrom, dateTo string) ([]domain.ProductHistoryRow, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1 AND ($2 = '' OR event = $2)
          AND (NULLIF($3, '') IS NULL OR created_at >= NULLIF($3, '')::timestamptz)
          AND (NULLIF($4, '') IS NULL OR created_at <= NULLIF($4, '')::timestamptz)
        ORDER BY created_at, id`,
        id.Value(), eventType, dateFrom, dateTo,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    history := []domain.ProductHistoryRow{}
    for rows.Next() {
        var eventID, eventType string
        var payload []byte
        if err := rows.Scan(&eventID, &eventType, &payload); err != nil {
            return nil, err
        }

        switch domain.ProductEvent(eventType) {
        case domain.ProductEventCreated:
            var p struct {
                Name string `json:"name"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                ID:    eventID,
                Event: domain.ProductEventCreated,
                Name:  p.Name,
            })
        case domain.ProductEventUpdated:
            var p struct {
                Name string `json:"name"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                ID:    eventID,
                Event: domain.ProductEventUpdated,
                Name:  p.Name,
            })
        case domain.ProductEventApproved:
            var p struct {
                ModeratorID   string `json:"moderator_id"`
                Name          string `json:"name"`
                ApproveReason string `json:"approve_reason"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                ID:            eventID,
                Event:         domain.ProductEventApproved,
                ModeratorID:   p.ModeratorID,
                Name:          p.Name,
                ApproveReason: domain.ProductApproveReason(p.ApproveReason),
            })
        case domain.ProductEventRejected:
            var p struct {
                ModeratorID     string `json:"moderator_id"`
                Name            string `json:"name"`
                RejectionReason string `json:"rejection_reason"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                ID:              eventID,
                Event:           domain.ProductEventRejected,
                ModeratorID:     p.ModeratorID,
                Name:            p.Name,
                RejectionReason: domain.ProductRejectionReason(p.RejectionReason),
            })
        case domain.ProductEventAutoApproved:
            var p struct {
                Name          string `json:"name"`
                ApproveReason string `json:"approve_reason"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                ID:            eventID,
                Event:         domain.ProductEventAutoApproved,
                Name:          p.Name,
                ApproveReason: domain.ProductApproveReason(p.ApproveReason),
            })
        case domain.ProductEventPriceChanged:
            var p struct {
                Price uint64 `json:"price"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                Event: domain.ProductEventPriceChanged,
                Price: p.Price,
            })
        case domain.ProductEventQuantityChanged:
            var p struct {
                Quantity uint64 `json:"quantity"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                Event:    domain.ProductEventQuantityChanged,
                Quantity: p.Quantity,
            })
        case domain.ProductEventBlocked:
            var p struct {
                Reason string `json:"reason"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                Event:  domain.ProductEventBlocked,
                Reason: p.Reason,
            })
        case domain.ProductEventDeleted:
            var p struct {
                Reason string `json:"reason"`
            }
            if err := json.Unmarshal(payload, &p); err != nil {
                return nil, err
            }
            history = append(history, domain.ProductHistoryRow{
                Event:  domain.ProductEventDeleted,
                Reason: p.Reason,
            })
        }
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return history, nil
}

func (r *Repository) PendingProducts(ctx context.Context, page, limit uint64) ([]*domain.Product, error) {
    if page == 0 {
        page = 1
    }

    var limitArg interface{} = limit
    if limit == 0 {
        limitArg = nil
    }

    offset := (page - 1) * limit

    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, category, price, quantity, description, version
        FROM product
        WHERE status = 'pending'
        ORDER BY created_at
        LIMIT $1 OFFSET $2`,
        limitArg, offset,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := []*domain.Product{}
    for rows.Next() {
        var idStr, name, userID, category, description string
        var price, quantity uint64
        var version int
        if err := rows.Scan(&idStr, &name, &userID, &category, &price, &quantity, &description, &version); err != nil {
            return nil, err
        }

        product, err := buildProduct(idStr, name, userID, category, price, quantity, version, description)
        if err != nil {
            return nil, err
        }

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *Repository) RejectedProducts(ctx context.Context) ([]*domain.Product, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, category, price, quantity, description, version, COALESCE(rejection_reason, '')
        FROM product
        WHERE status = 'rejected'
        ORDER BY created_at`,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := []*domain.Product{}
    for rows.Next() {
        var idStr, name, userID, category, description, rejectionReason string
        var price, quantity uint64
        var version int
        if err := rows.Scan(&idStr, &name, &userID, &category, &price, &quantity, &description, &version, &rejectionReason); err != nil {
            return nil, err
        }

        product, err := buildProduct(idStr, name, userID, category, price, quantity, version, description)
        if err != nil {
            return nil, err
        }

        versionVO, err := pkgversion.NewVersion(version)
        if err != nil {
            return nil, err
        }

        product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductRejected{
            ID:              product.ID(),
            RejectionReason: domain.ProductRejectionReason(rejectionReason),
        }))
        product.CleanEventList()

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func (r *Repository) ListProducts(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]*domain.Product, error) {
    orderBy := "created_at"
    if sortBy == "price" {
        orderBy = "price"
    }

    direction := "ASC"
    if strings.EqualFold(sortOrder, "desc") {
        direction = "DESC"
    }

    query := fmt.Sprintf(`
        SELECT id, name, user_id, category, price, quantity, description, version, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE ($1 = '' OR status = $1) AND ($2 = '' OR category = $2)
          AND ($3 = 0 OR price >= $3) AND ($4 = 0 OR price <= $4)
          AND (NULLIF($5, '') IS NULL OR created_at >= NULLIF($5, '')::timestamptz)
          AND (NULLIF($6, '') IS NULL OR created_at <= NULLIF($6, '')::timestamptz)
        ORDER BY %s %s`, orderBy, direction)

    rows, err := r.pool.Query(ctx, query, string(status), category, priceFrom, priceTo, createdFrom, createdTo)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := []*domain.Product{}
    for rows.Next() {
        var idStr, name, userID, category, description, dbStatus, approveReason, rejectionReason string
        var price, quantity uint64
        var version int
        if err := rows.Scan(&idStr, &name, &userID, &category, &price, &quantity, &description, &version, &dbStatus, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product, err := buildProduct(idStr, name, userID, category, price, quantity, version, description)
        if err != nil {
            return nil, err
        }

        versionVO, err := pkgversion.NewVersion(version)
        if err != nil {
            return nil, err
        }

        switch domain.ProductStatus(dbStatus) {
        case domain.ProductStatusApproved:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductApproved{
                ID:            product.ID(),
                ApproveReason: domain.ProductApproveReason(approveReason),
            }))
        case domain.ProductStatusRejected:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductRejected{
                ID:              product.ID(),
                RejectionReason: domain.ProductRejectionReason(rejectionReason),
            }))
        case domain.ProductStatusDeleted:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductDeleted{
                ID: product.ID(),
            }))
        case domain.ProductStatusBlocked:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductBlocked{
                ID: product.ID(),
            }))
        }
        product.CleanEventList()

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}
func (r *Repository) SearchProducts(ctx context.Context, query, searchIn string) ([]*domain.Product, error) {
    whereClause := "name ILIKE '%' || $1 || '%'"
    if searchIn == "description" {
        whereClause = "description ILIKE '%' || $1 || '%'"
    } else if searchIn == "all" {
        whereClause = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
    }

    sqlQuery := fmt.Sprintf(`
        SELECT id, name, user_id, category, price, quantity, description, version, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, '')
        FROM product
        WHERE %s
        ORDER BY created_at`, whereClause)

    rows, err := r.pool.Query(ctx, sqlQuery, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    products := []*domain.Product{}
    for rows.Next() {
        var idStr, name, userID, category, description, dbStatus, approveReason, rejectionReason string
        var price, quantity uint64
        var version int
        if err := rows.Scan(&idStr, &name, &userID, &category, &price, &quantity, &description, &version, &dbStatus, &approveReason, &rejectionReason); err != nil {
            return nil, err
        }

        product, err := buildProduct(idStr, name, userID, category, price, quantity, version, description)
        if err != nil {
            return nil, err
        }

        versionVO, err := pkgversion.NewVersion(version)
        if err != nil {
            return nil, err
        }

        switch domain.ProductStatus(dbStatus) {
        case domain.ProductStatusApproved:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductApproved{
                ID:            product.ID(),
                ApproveReason: domain.ProductApproveReason(approveReason),
            }))
        case domain.ProductStatusRejected:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductRejected{
                ID:              product.ID(),
                RejectionReason: domain.ProductRejectionReason(rejectionReason),
            }))
        case domain.ProductStatusDeleted:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductDeleted{
                ID: product.ID(),
            }))
        case domain.ProductStatusBlocked:
            product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductBlocked{
                ID: product.ID(),
            }))
        }
        product.CleanEventList()

        products = append(products, product)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return products, nil
}

func buildProduct(idStr, name, userID, category string, price, quantity uint64, version int, description string) (*domain.Product, error) {
    id, err := domain.NewProductID(idStr)
    if err != nil {
        return nil, err
    }

    userIDVO, err := domain.NewUserID(userID)
    if err != nil {
        return nil, err
    }

    nameVO, err := domain.NewProductName(name)
    if err != nil {
        return nil, err
    }

    versionVO, err := pkgversion.NewVersion(version)
    if err != nil {
        return nil, err
    }

    product := domain.NewProduct(id)
    product.AddAndApplyEvent(pkgdomain.NewEvent(versionVO, domain.ProductCreated{
        ID:          id,
        UserID:      userIDVO,
        Name:        nameVO,
        Category:    domain.NewProductCategory(category),
        Price:       domain.NewProductPrice(price),
        Quantity:    domain.NewProductQuantity(quantity),
        Description: domain.NewProductDescription(description),
        IdempotencyKey: "",
    }))
    product.CleanEventList()

    return product, nil
}

func (r *Repository) ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
    var fromArg, toArg interface{}
    fromArg = dateFrom
    if dateFrom == "" {
        fromArg = nil
    }
    toArg = dateTo
    if dateTo == "" {
        toArg = nil
    }

    var created, approved, rejected uint64
    err := r.pool.QueryRow(ctx, `
        SELECT
            COUNT(*) FILTER (WHERE event = 'product_created'),
            COUNT(*) FILTER (WHERE event = 'product_approved'),
            COUNT(*) FILTER (WHERE event = 'product_rejected')
        FROM event
        WHERE (created_at >= $1::timestamptz OR $1 IS NULL)
          AND (created_at <= $2::timestamptz OR $2 IS NULL)`,
        fromArg, toArg,
    ).Scan(&created, &approved, &rejected)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    byModerator, err := r.moderatorStats(ctx, fromArg, toArg)
    if err != nil {
        return domain.ModerationStats{}, err
    }

    return domain.ModerationStats{
        PeriodStart:   dateFrom,
        PeriodEnd:     dateTo,
        TotalCreated:  created,
        TotalApproved: approved,
        TotalRejected: rejected,
        ByModerator:   byModerator,
    }, nil
}

func (r *Repository) moderatorStats(ctx context.Context, fromArg, toArg interface{}) ([]domain.ModeratorStat, error) {
    rows, err := r.pool.Query(ctx, `
        SELECT payload->>'moderator_id' AS moderator_id,
               COUNT(*) FILTER (WHERE event = 'product_approved') AS approved,
               COUNT(*) FILTER (WHERE event = 'product_rejected') AS rejected
        FROM event
        WHERE (created_at >= $1::timestamptz OR $1 IS NULL)
          AND (created_at <= $2::timestamptz OR $2 IS NULL)
          AND event IN ('product_approved', 'product_rejected')
          AND payload->>'moderator_id' IS NOT NULL
        GROUP BY payload->>'moderator_id'`,
        fromArg, toArg,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    stats := []domain.ModeratorStat{}
    for rows.Next() {
        var moderatorID string
        var approved, rejected uint64
        if err := rows.Scan(&moderatorID, &approved, &rejected); err != nil {
            return nil, err
        }

        stats = append(stats, domain.ModeratorStat{
            ModeratorID:   moderatorID,
            TotalApproved: approved,
            TotalRejected: rejected,
        })
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return stats, nil
}

func isAlreadyExists(err error) bool {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) {
        return pgErr.Code == "23505"
    }

    return false
}

func isIdempotencyConflict(err error) bool {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) {
        return pgErr.ConstraintName == "product_idempotency_key_idx"
    }

    return false
}