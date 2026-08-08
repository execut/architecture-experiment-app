package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"architecture-bricks/app/products/domain"
)

type eventPayload struct {
	ModeratorID     string `json:"moderator_id"`
	Name            string `json:"name"`
	ApproveReason   string `json:"approve_reason"`
	RejectionReason string `json:"rejection_reason"`
	Reason          string `json:"reason"`
	Price           uint64 `json:"price"`
	Quantity        uint64 `json:"quantity"`
}

// ProductRepository — реализация репозитория товаров.
type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(ctx context.Context, databaseURL string) (*ProductRepository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &ProductRepository{pool: pool}, nil
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	var idempotencyKey any
	if product.IdempotencyKey() != "" {
		idempotencyKey = product.IdempotencyKey()
	}

	_, err := r.pool.Exec(ctx,
		`INSERT INTO product (id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, idempotency_key, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW())`,
		product.ID(), product.Name(), product.UserID(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.Version(), idempotencyKey,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if product.IdempotencyKey() != "" {
				var existingID string
				if err := r.pool.QueryRow(ctx,
					`SELECT id FROM product WHERE idempotency_key = $1`, product.IdempotencyKey(),
				).Scan(&existingID); err == nil && existingID == product.ID() {
					return nil
				}
			}

			return domain.ErrProductAlreadyExists
		}

		return err
	}

	return nil
}

func (r *ProductRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	product, err := scanProduct(r.pool.QueryRow(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product WHERE id = $1`,
		id,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}

		return nil, err
	}

	return product, nil
}

func (r *ProductRepository) ListByStatus(ctx context.Context, status string) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product WHERE status = $1`,
		status,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *ProductRepository) ListByStatusPaged(ctx context.Context, status string, limit, offset uint64) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product WHERE status = $1 ORDER BY created_at LIMIT $2 OFFSET $3`,
		status, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *ProductRepository) ListAll(ctx context.Context) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *ProductRepository) ListFiltered(ctx context.Context, status, category string, priceFrom, priceTo uint64, sortBy, sortOrder string, createdFrom, createdTo string) ([]*domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product WHERE 1 = 1`
	args := make([]any, 0)

	if status != "" {
		args = append(args, status)
		query += fmt.Sprintf(` AND status = $%d`, len(args))
	}

	if category != "" {
		args = append(args, category)
		query += fmt.Sprintf(` AND category = $%d`, len(args))
	}

	if priceFrom > 0 {
		args = append(args, priceFrom)
		query += fmt.Sprintf(` AND price >= $%d`, len(args))
	}

	if priceTo > 0 {
		args = append(args, priceTo)
		query += fmt.Sprintf(` AND price <= $%d`, len(args))
	}

	if createdFrom != "" {
		args = append(args, createdFrom)
		query += fmt.Sprintf(` AND created_at >= $%d`, len(args))
	}

	if createdTo != "" {
		args = append(args, createdTo)
		query += fmt.Sprintf(` AND created_at <= $%d`, len(args))
	}

	order := "ASC"
	if sortOrder == "desc" {
		order = "DESC"
	}

	switch sortBy {
	case "price":
		query += fmt.Sprintf(` ORDER BY price %s`, order)
	case "created_at":
		query += fmt.Sprintf(` ORDER BY created_at %s`, order)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *ProductRepository) Search(ctx context.Context, query, searchIn string) ([]*domain.Product, error) {
	where := `name ILIKE $1`
	switch searchIn {
	case "description":
		where = `description ILIKE $1`
	case "all":
		where = `name ILIKE $1 OR description ILIKE $1`
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, created_at, updated_at FROM product WHERE `+where,
		"%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProducts(rows pgx.Rows) ([]*domain.Product, error) {
	products := make([]*domain.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, rows.Err()
}

func scanProduct(scanner rowScanner) (*domain.Product, error) {
	var (
		id              string
		name            string
		userID          string
		category        string
		description     string
		price           uint64
		quantity        uint64
		lowStock        uint64
		status          string
		approveReason   *string
		rejectionReason *string
		version         int
		createdAt       time.Time
		updatedAt       *time.Time
	)

	err := scanner.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStock, &status, &approveReason, &rejectionReason, &version, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	approvedReason := ""
	if approveReason != nil {
		approvedReason = *approveReason
	}

	rejectedReason := ""
	if rejectionReason != nil {
		rejectedReason = *rejectionReason
	}

	updated := ""
	if updatedAt != nil {
		updated = updatedAt.Format(time.RFC3339)
	}

	return domain.RestoreProduct(id, userID, name, category, description, price, quantity, lowStock, status, approvedReason, rejectedReason, version, createdAt.Format(time.RFC3339), updated)
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE product SET name = $1, category = $2, description = $3, price = $4, quantity = $5, status = $6, approve_reason = $7, rejection_reason = $8, version = version + 1, updated_at = NOW() WHERE id = $9 AND version = $10`,
		product.Name(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.Status(), product.ApproveReason(), product.RejectionReason(), product.ID(), product.Version()-1,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}

func (r *ProductRepository) SaveEvent(ctx context.Context, productID string, event *domain.Event) error {
	payload, err := json.Marshal(eventPayload{
		ModeratorID:     event.ModeratorID(),
		Name:            event.Name(),
		ApproveReason:   event.ApproveReason(),
		RejectionReason: event.RejectionReason(),
		Reason:          event.Reason(),
		Price:           event.Price(),
		Quantity:        event.Quantity(),
	})
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		event.ID(), productID, event.EventType(), payload,
	)

	return err
}

func (r *ProductRepository) ListEvents(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]*domain.Event, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	args := []any{productID}

	if eventType != "" {
		args = append(args, eventType)
		query += fmt.Sprintf(` AND event = $%d`, len(args))
	}

	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(` AND created_at >= $%d`, len(args))
	}

	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(` AND created_at <= $%d`, len(args))
	}

	query += ` ORDER BY created_at, id`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*domain.Event, 0)
	for rows.Next() {
		var (
			id        string
			eventType string
			payload   []byte
		)
		if err := rows.Scan(&id, &eventType, &payload); err != nil {
			return nil, err
		}

		var p eventPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}

		events = append(events, domain.RestoreEvent(id, eventType, p.ModeratorID, p.Name, p.ApproveReason, p.RejectionReason, p.Reason, p.Price, p.Quantity))
	}

	return events, rows.Err()
}

func (r *ProductRepository) ModerationStatistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
	var stats domain.ModerationStats

	err := r.pool.QueryRow(ctx,
		`SELECT
			COUNT(*) FILTER (WHERE created_at BETWEEN $1 AND $2),
			COUNT(*) FILTER (WHERE status = 'approved' AND created_at BETWEEN $1 AND $2),
			COUNT(*) FILTER (WHERE status = 'rejected' AND created_at BETWEEN $1 AND $2)
		 FROM product WHERE created_at BETWEEN $1 AND $2`,
		dateFrom, dateTo,
	).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	stats.ByModerator, err = r.moderatorStats(ctx, dateFrom, dateTo)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	return stats, nil
}

func (r *ProductRepository) moderatorStats(ctx context.Context, dateFrom, dateTo string) ([]domain.ModeratorStat, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT e.payload->>'moderator_id',
		        COUNT(*) FILTER (WHERE e.event = 'product_approved'),
		        COUNT(*) FILTER (WHERE e.event = 'product_rejected'),
		        COALESCE(AVG(EXTRACT(EPOCH FROM (e.created_at - p.created_at))), 0)
		 FROM event e
		 JOIN product p ON p.id = e.entry_id
		 WHERE e.event IN ('product_approved', 'product_rejected')
		   AND e.created_at BETWEEN $1 AND $2
		 GROUP BY e.payload->>'moderator_id'`,
		dateFrom, dateTo,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]domain.ModeratorStat, 0)
	for rows.Next() {
		var (
			mid        string
			approved   uint64
			rejected   uint64
			avgSeconds float64
		)
		if err := rows.Scan(&mid, &approved, &rejected, &avgSeconds); err != nil {
			return nil, err
		}

		stats = append(stats, domain.ModeratorStat{
			ModeratorID:    mid,
			TotalApproved:  approved,
			TotalRejected:  rejected,
			AvgTimeSeconds: avgSeconds,
		})
	}

	return stats, rows.Err()
}
