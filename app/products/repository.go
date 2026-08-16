package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.ProductRepository = (*ProductRepository)(nil)

// ProductRepository — реализация репозитория товара поверх PostgreSQL.
type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product, events []domain.Event) error {
	if key := product.IdempotencyKey(); key != "" {
		existingID, err := r.idByKey(ctx, key)
		if err == nil {
			if existingID == product.ID() {
				return nil
			}

			return domain.ErrProductAlreadyExists
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var idempotencyKey interface{}
	if product.IdempotencyKey() != "" {
		idempotencyKey = product.IdempotencyKey()
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO product (id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, updated_at, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), $13)`,
		product.ID(), product.Name(), product.UserID(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.Version(), idempotencyKey,
	)
	if err != nil {
		return r.mapError(err)
	}

	base := time.Now()
	for i, event := range events {
		if err := r.insertEvent(ctx, tx, product.ID(), event, base.Add(time.Duration(i)*time.Microsecond)); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) idByKey(ctx context.Context, key string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT id FROM product WHERE idempotency_key = $1`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrProductNotFound
	}

	return id, err
}

func (r *ProductRepository) insertEvent(ctx context.Context, tx pgx.Tx, productID string, event domain.Event, createdAt time.Time) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO event (id, entry_id, event, payload, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		uuid.NewString(), productID, event.Type, payload, createdAt,
	)

	return err
}

func (r *ProductRepository) mapError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrProductAlreadyExists
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}

	return err
}

func (r *ProductRepository) Get(ctx context.Context, id string) (*domain.Product, error) {
	var (
		productID        string
		userID           string
		name             string
		category         string
		description      string
		price            uint64
		quantity         uint64
		lowStockThreshold uint64
		status           string
		approveReason    string
		rejectionReason  string
		version          int
		createdAt        time.Time
		updatedAt        time.Time
	)

	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, name, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at, COALESCE(updated_at, created_at)
		FROM product
		WHERE id = $1`, id,
	).Scan(&productID, &userID, &name, &category, &description, &price, &quantity, &lowStockThreshold, &status, &approveReason, &rejectionReason, &version, &createdAt, &updatedAt)
	if err != nil {
		return nil, r.mapError(err)
	}

	return domain.NewExistingProduct(productID, userID, name, category, description, price, quantity, lowStockThreshold, status, approveReason, rejectionReason, version, createdAt.Format(time.RFC3339), updatedAt.Format(time.RFC3339))
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product, events []domain.Event) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE product
		SET name = $1, category = $2, description = $3, price = $4, quantity = $5, low_stock_threshold = $6, status = $7, approve_reason = $8, rejection_reason = $9, version = version + 1, updated_at = NOW()
		WHERE id = $10 AND version = $11`,
		product.Name(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.ID(), product.Version()-1,
	)
	if err != nil {
		return r.mapError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	base := time.Now()
	for i, event := range events {
		if err := r.insertEvent(ctx, tx, product.ID(), event, base.Add(time.Duration(i)*time.Microsecond)); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) ListEvents(ctx context.Context, productID string, eventType string, dateFrom string, dateTo string) ([]domain.Event, error) {
	query := `
		SELECT id, event, payload
		FROM event
		WHERE entry_id = $1`
	args := []interface{}{productID}
	if eventType != "" {
		args = append(args, eventType)
		query += fmt.Sprintf(" AND event = $%d", len(args))
	}
	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d::date", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d::date", len(args))
	}
	query += " ORDER BY created_at"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			id      string
			evType  string
			payload []byte
		)

		if err := rows.Scan(&id, &evType, &payload); err != nil {
			return nil, err
		}

		var event domain.Event
		if err := json.Unmarshal(payload, &event); err != nil {
			return nil, err
		}

		event.ID = id
		event.Type = evType
		if evType == domain.EventProductPriceChanged || evType == domain.EventProductQuantityChanged {
			event.ID = ""
		}
		events = append(events, event)
	}

	return events, rows.Err()
}

func (r *ProductRepository) ListByStatus(ctx context.Context, status string, limit uint64, offset uint64) ([]*domain.Product, error) {
	query := `
		SELECT id, user_id, name, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at, COALESCE(updated_at, created_at)
		FROM product
		WHERE status = $1`

	args := []interface{}{status}
	if limit > 0 {
		args = append(args, limit, offset)
		query += fmt.Sprintf(" ORDER BY created_at LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	} else {
		query += " ORDER BY created_at"
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return scanProducts(rows)
}

func (r *ProductRepository) ListAll(ctx context.Context) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, name, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at, COALESCE(updated_at, created_at)
		FROM product
		ORDER BY created_at`)
	if err != nil {
		return nil, err
	}

	return scanProducts(rows)
}

func (r *ProductRepository) List(ctx context.Context, status string, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
	query := `
		SELECT id, user_id, name, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at, COALESCE(updated_at, created_at)
		FROM product`

	conditions := make([]string, 0, 6)
	args := make([]interface{}, 0, 6)
	if status != "" {
		args = append(args, status)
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
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", len(args)))
	}
	if createdTo != "" {
		args = append(args, createdTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	sortColumn := "created_at"
	if sortBy == "price" {
		sortColumn = "price"
	}

	order := "ASC"
	if strings.EqualFold(sortOrder, "desc") {
		order = "DESC"
	}

	query += " ORDER BY " + sortColumn + " " + order

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return scanProducts(rows)
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
	where := "name ILIKE '%' || $1 || '%'"
	switch searchIn {
	case "description":
		where = "description ILIKE '%' || $1 || '%'"
	case "all":
		where = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, name, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version, created_at, COALESCE(updated_at, created_at)
		FROM product
		WHERE `+where+` AND status <> 'deleted'
		ORDER BY created_at`, query)
	if err != nil {
		return nil, err
	}

	return scanProducts(rows)
}

func (r *ProductRepository) ModerationStats(ctx context.Context, dateFrom time.Time, dateTo time.Time) (domain.ModerationStats, error) {
	var stats domain.ModerationStats

	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE event = 'product_created'),
			COUNT(*) FILTER (WHERE event = 'product_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1 AND created_at <= $2`,
		dateFrom, dateTo,
	).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT payload->>'ModeratorID' AS moderator,
			COUNT(*) FILTER (WHERE event = 'product_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1 AND created_at <= $2
			AND (event = 'product_approved' OR event = 'product_rejected')
			AND payload->>'ModeratorID' IS NOT NULL
		GROUP BY moderator`,
		dateFrom, dateTo,
	)
	if err != nil {
		return domain.ModerationStats{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var ms domain.ModeratorStat
		if err := rows.Scan(&ms.ModeratorID, &ms.TotalApproved, &ms.TotalRejected); err != nil {
			return domain.ModerationStats{}, err
		}

		stats.ByModerator = append(stats.ByModerator, ms)
	}

	return stats, rows.Err()
}

func scanProducts(rows pgx.Rows) ([]*domain.Product, error) {
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		var (
			id                string
			userID            string
			name              string
			category          string
			description       string
			price             uint64
			quantity          uint64
			lowStockThreshold uint64
			status            string
			approveReason     string
			rejectionReason   string
			version           int
			createdAt         time.Time
			updatedAt         time.Time
		)

		if err := rows.Scan(&id, &userID, &name, &category, &description, &price, &quantity, &lowStockThreshold, &status, &approveReason, &rejectionReason, &version, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		product, err := domain.NewExistingProduct(id, userID, name, category, description, price, quantity, lowStockThreshold, status, approveReason, rejectionReason, version, createdAt.Format(time.RFC3339), updatedAt.Format(time.RFC3339))
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, rows.Err()
}
