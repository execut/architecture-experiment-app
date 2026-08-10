package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"architecture-bricks/app/products/domain"
	biz "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	vo "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*Repository)(nil)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(ctx context.Context, databaseURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Repository{pool: pool}, nil
}

func (r *Repository) Load(ctx context.Context, product *domain.Product) error {
	var productID string
	var productName string
	var userID string
	var category string
	var price uint64
	var quantity uint64
	var description string
	var status string
	var approveReason, rejectionReason *string
	var dbVersion int
	var createdAt, updatedAt string

	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name, user_id::text, category, price, quantity, description, status, approve_reason, rejection_reason, version, created_at::text, COALESCE(updated_at, created_at)::text
		FROM product
		WHERE id = $1
	`, product.ID()).Scan(&productID, &productName, &userID, &category, &price, &quantity, &description, &status, &approveReason, &rejectionReason, &dbVersion, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrProductNotFound
		}

		return err
	}

	version, err := vo.NewVersion(dbVersion)
	if err != nil {
		return err
	}

	product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductCreatedPayload{
		Name:        productName,
		User:        userID,
		Category:    category,
		Price:       price,
		Quantity:    quantity,
		Description: description,
	}))

	if status == string(domain.ProductStatusApproved) && approveReason != nil {
		if *approveReason == string(domain.ProductApproveReasonAuto) {
			product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductAutoApprovedPayload{
				ApproveReason: *approveReason,
			}))
		} else {
			product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductApprovedPayload{
				ModeratorID:   "",
				ApproveReason: *approveReason,
			}))
		}
	} else if status == string(domain.ProductStatusRejected) && rejectionReason != nil {
		product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductRejectedPayload{
			ModeratorID:     "",
			RejectionReason: *rejectionReason,
		}))
	} else if status == string(domain.ProductStatusDeleted) {
		product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductDeletedPayload{}))
	} else if status == string(domain.ProductStatusBlocked) {
		product.AddAndApplyEvent(biz.NewEvent(version, domain.ProductBlockedPayload{}))
	}

	product.CleanEventList()

	product.SetTimestamps(createdAt, updatedAt)

	return nil
}

func (r *Repository) Save(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	productID := product.ID()

	for _, event := range product.EventList() {
		switch payload := event.Payload().(type) {
		case domain.ProductCreatedPayload:
			var idempotencyKey any
			if product.IdempotencyKey() != "" {
				idempotencyKey = product.IdempotencyKey()
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO product (id, name, user_id, status, category, price, quantity, description, updated_at, idempotency_key)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), $9)
			`, productID, product.Name(), product.UserID(), string(product.Status()), product.Category(), product.Price(), product.Quantity(), product.Description(), idempotencyKey)
			if err != nil {
				return mapCreateProductError(err)
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"name": payload.Name})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_created", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductRenamedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET name = $1, status = $2, approve_reason = NULL, rejection_reason = NULL, version = version + 1
				WHERE id = $3 AND version = $4
			`, product.Name(), string(product.Status()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"name": product.Name()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_updated", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductApprovedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, approve_reason = $2, rejection_reason = NULL, version = version + 1
				WHERE id = $3 AND version = $4
			`, string(product.Status()), string(product.ApproveReason()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{
				"name":           product.Name(),
				"moderator_id":   payload.ModeratorID,
				"approve_reason": payload.ApproveReason,
			})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_approved", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductRejectedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, rejection_reason = $2, approve_reason = NULL, version = version + 1
				WHERE id = $3 AND version = $4
			`, string(product.Status()), string(product.RejectionReason()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{
				"name":             product.Name(),
				"moderator_id":     payload.ModeratorID,
				"rejection_reason": payload.RejectionReason,
			})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_rejected", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductAutoApprovedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, approve_reason = $2, rejection_reason = NULL, version = version + 1
				WHERE id = $3 AND version = $4
			`, string(product.Status()), string(product.ApproveReason()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{
				"name":           product.Name(),
				"approve_reason": payload.ApproveReason,
			})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_auto_approved", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductDeletedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, deleted_at = NOW(), version = version + 1
				WHERE id = $2 AND version = $3
			`, string(product.Status()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{
				"name":   product.Name(),
				"reason": payload.Reason,
			})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_deleted", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductRestoredPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, deleted_at = NULL, approve_reason = NULL, rejection_reason = NULL, version = version + 1
				WHERE id = $2 AND version = $3
			`, string(product.Status()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"name": product.Name()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_restored", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductPriceChangedPayload:
			var approveReason, rejectionReason any
			if product.ApproveReason() != "" {
				approveReason = string(product.ApproveReason())
			}
			if product.RejectionReason() != "" {
				rejectionReason = string(product.RejectionReason())
			}

			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET price = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1
				WHERE id = $5 AND version = $6
			`, product.Price(), string(product.Status()), approveReason, rejectionReason, productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"price": product.Price()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_price_changed", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductQuantityChangedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET quantity = $1, version = version + 1
				WHERE id = $2 AND version = $3
			`, product.Quantity(), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"quantity": product.Quantity()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_quantity_changed", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductCategoryChangedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET category = $1, version = version + 1
				WHERE id = $2 AND version = $3
			`, product.Category(), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"category": product.Category()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_category_changed", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductDescriptionChangedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET description = $1, version = version + 1
				WHERE id = $2 AND version = $3
			`, product.Description(), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"description": product.Description()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_description_changed", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductBlockedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, blocked_at = NOW(), version = version + 1
				WHERE id = $2 AND version = $3
			`, string(product.Status()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{
				"name":   product.Name(),
				"reason": payload.Reason,
			})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_blocked", string(eventPayload))
			if err != nil {
				return err
			}

		case domain.ProductUnblockedPayload:
			tag, err := tx.Exec(ctx, `
				UPDATE product
				SET status = $1, blocked_at = NULL, version = version + 1
				WHERE id = $2 AND version = $3
			`, string(product.Status()), productID, event.Version().Value()-1)
			if err != nil {
				return err
			}

			if tag.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}

			eventPayload, marshalErr := marshalEventPayload(map[string]any{"name": product.Name()})
			if marshalErr != nil {
				return marshalErr
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO event (id, entry_id, event, payload)
				VALUES ($1, $2, $3, $4::jsonb)
			`, uuid.NewString(), productID, "product_unblocked", string(eventPayload))
			if err != nil {
				return err
			}
		}
	}

	product.CleanEventList()

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	committed = true

	return nil
}

func (r *Repository) ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)
	`, key).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func marshalEventPayload(fields map[string]any) ([]byte, error) {
	return json.Marshal(fields)
}

func (r *Repository) ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
	from := dateFrom
	if from == "" {
		from = "1970-01-01"
	}
	to := dateTo
	if to == "" {
		to = "9999-12-31"
	}

	var stats domain.ModerationStats
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE event = 'product_created'),
			COUNT(*) FILTER (WHERE event = 'product_approved' OR event = 'product_auto_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz
	`, from, to).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(payload->>'moderator_id', ''),
			COUNT(*) FILTER (WHERE event = 'product_approved' OR event = 'product_auto_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz
		GROUP BY payload->>'moderator_id'
		ORDER BY payload->>'moderator_id'
	`, from, to)
	if err != nil {
		return domain.ModerationStats{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var m domain.ModeratorStat
		if err := rows.Scan(&m.ModeratorID, &m.TotalApproved, &m.TotalRejected); err != nil {
			return domain.ModerationStats{}, err
		}

		stats.ByModerator = append(stats.ByModerator, m)
	}

	if err := rows.Err(); err != nil {
		return domain.ModerationStats{}, err
	}

	return stats, nil
}

func (r *Repository) ListSearch(ctx context.Context, query string, searchIn string) ([]domain.Product, error) {
	condition := "name ILIKE '%' || $1 || '%'"
	switch searchIn {
	case "description":
		condition = "description ILIKE '%' || $1 || '%'"
	case "all":
		condition = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
	}

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id::text, name, user_id::text, category, price, quantity, description
		FROM product
		WHERE %s
		ORDER BY created_at
	`, condition), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var id, name, userID, category, description string
		var price uint64
		var quantity uint64
		if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &description); err != nil {
			return nil, err
		}

		productID, _ := domain.NewProductID(id)
		product := domain.NewProduct(productID)
		product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductCreatedPayload{
			Name:        name,
			User:        userID,
			Category:    category,
			Price:       price,
			Quantity:    quantity,
			Description: description,
		}))
		product.CleanEventList()

		products = append(products, *product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *Repository) ListFiltered(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder string, createdFrom, createdTo string) ([]domain.Product, error) {
	query := `SELECT id::text, name, user_id::text, category, price, quantity, description, status, approve_reason, rejection_reason FROM product`
	var conditions []string
	var args []any

	if status != "" {
		args = append(args, string(status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if category != "" {
		args = append(args, category)
		conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
	}
	if priceFrom > 0 {
		args = append(args, priceFrom)
		conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)))
	}
	if priceTo > 0 {
		args = append(args, priceTo)
		conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)))
	}
	if createdFrom != "" {
		args = append(args, createdFrom)
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::timestamptz", len(args)))
	}
	if createdTo != "" {
		args = append(args, createdTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::timestamptz", len(args)))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy := "created_at"
	direction := "ASC"
	if sortBy == "price" {
		orderBy = "price"
	}
	if strings.EqualFold(sortOrder, "desc") {
		direction = "DESC"
	}
	query += " ORDER BY " + orderBy + " " + direction

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var id, name, userID, category, rowStatus, description string
		var price uint64
		var quantity uint64
		var approveReason, rejectionReason *string
		if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &description, &rowStatus, &approveReason, &rejectionReason); err != nil {
			return nil, err
		}

		productID, _ := domain.NewProductID(id)
		product := domain.NewProduct(productID)
		product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductCreatedPayload{
			Name:        name,
			User:        userID,
			Category:    category,
			Price:       price,
			Quantity:    quantity,
			Description: description,
		}))

		switch domain.ProductStatus(rowStatus) {
		case domain.ProductStatusApproved:
			if approveReason != nil {
				reason := *approveReason
				if reason == string(domain.ProductApproveReasonAuto) {
					product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductAutoApprovedPayload{
						ApproveReason: reason,
					}))
				} else {
					product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductApprovedPayload{
						ApproveReason: reason,
					}))
				}
			}
		case domain.ProductStatusRejected:
			if rejectionReason != nil {
				product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductRejectedPayload{
					RejectionReason: *rejectionReason,
				}))
			}
		case domain.ProductStatusDeleted:
			product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductDeletedPayload{}))
		case domain.ProductStatusBlocked:
			product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductBlockedPayload{}))
		}

		product.CleanEventList()

		products = append(products, *product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *Repository) ListRejected(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, user_id::text, category, price, quantity, description, COALESCE(rejection_reason, '')
		FROM product
		WHERE status = $1
		ORDER BY created_at
	`, string(domain.ProductStatusRejected))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var id, name, userID, category, rejectionReason, description string
		var price uint64
		var quantity uint64
		if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &description, &rejectionReason); err != nil {
			return nil, err
		}

		productID, _ := domain.NewProductID(id)
		product := domain.NewProduct(productID)
		product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductCreatedPayload{
			Name:        name,
			User:        userID,
			Category:    category,
			Price:       price,
			Quantity:    quantity,
			Description: description,
		}))
		product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductRejectedPayload{
			RejectionReason: rejectionReason,
		}))
		product.CleanEventList()

		products = append(products, *product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *Repository) ListPending(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
	query := `
		SELECT id::text, name, user_id::text, category, price, quantity, description
		FROM product
		WHERE status = $1
		ORDER BY created_at`
	args := []any{string(domain.ProductStatusPending)}

	if limit > 0 {
		if page == 0 {
			page = 1
		}
		args = append(args, limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
		args = append(args, (page-1)*limit)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var id, name, userID, category, description string
		var price uint64
		var quantity uint64
		if err := rows.Scan(&id, &name, &userID, &category, &price, &quantity, &description); err != nil {
			return nil, err
		}

		productID, _ := domain.NewProductID(id)
		product := domain.NewProduct(productID)
		product.AddAndApplyEvent(biz.NewEvent(vo.NewInitialVersion(), domain.ProductCreatedPayload{
			Name:        name,
			User:        userID,
			Category:    category,
			Price:       price,
			Quantity:    quantity,
			Description: description,
		}))
		product.CleanEventList()

		products = append(products, *product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func mapCreateProductError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrProductAlreadyExists
	}

	return err
}

func (r *Repository) GetHistory(
	ctx context.Context,
	id string,
	eventType, dateFrom, dateTo string,
) ([]domain.ProductHistoryRow, error) {
	query := `
		SELECT id::text, event, payload
		FROM event
		WHERE entry_id = $1`
	args := []any{id}

	if eventType != "" {
		args = append(args, eventType)
		query += fmt.Sprintf(" AND event = $%d", len(args))
	}
	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d::timestamptz", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d::timestamptz", len(args))
	}

	query += " ORDER BY created_at, ctid"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := make([]domain.ProductHistoryRow, 0)
	for rows.Next() {
		row := domain.ProductHistoryRow{}
		var payload []byte

		if err := rows.Scan(&row.ID, &row.Event, &payload); err != nil {
			return nil, err
		}

		if row.Event == "product_quantity_changed" || row.Event == "product_price_changed" {
			row.ID = ""
		}

		var payloadData map[string]any
		if err := json.Unmarshal(payload, &payloadData); err != nil {
			return nil, err
		}

		if name, ok := payloadData["name"].(string); ok {
			row.Name = name
		}
		if moderatorID, ok := payloadData["moderator_id"].(string); ok {
			row.ModeratorID = moderatorID
		}
		if approveReason, ok := payloadData["approve_reason"].(string); ok {
			row.ApproveReason = approveReason
		}
		if rejectionReason, ok := payloadData["rejection_reason"].(string); ok {
			row.RejectionReason = rejectionReason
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
