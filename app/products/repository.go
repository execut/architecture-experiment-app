package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"architecture-bricks/app/products/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var idempotencyKey interface{}
	if product.IdempotencyKey() != "" {
		idempotencyKey = product.IdempotencyKey()
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO product (id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason, version, updated_at, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), $13)`,
		product.ID(), product.Name(), product.UserID(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.Version(), idempotencyKey,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if product.IdempotencyKey() != "" {
				var exists bool
				if checkErr := r.pool.QueryRow(ctx,
					`SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, product.IdempotencyKey(),
				).Scan(&exists); checkErr == nil && exists {
					return nil
				}
			}

			return domain.ErrProductAlreadyExists
		}

		return err
	}

	for _, event := range product.EventList() {
		payload, err := json.Marshal(event.Payload())
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), product.ID(), eventName(event.Payload()), payload,
		)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	product.CleanEventList()

	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, productID string) (*domain.Product, error) {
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
		approveReason   string
		rejectionReason string
		createdAt       string
		updatedAt       string
		version         int64
	)

	err := r.pool.QueryRow(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at::text, ''), version FROM product WHERE id = $1`, productID,
	).Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStock, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	return domain.LoadProduct(id, name, userID, category, description, price, quantity, lowStock, domain.ProductStatus(status), domain.ProductApproveReason(approveReason), domain.ProductRejectionReason(rejectionReason), createdAt, updatedAt, version)
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
	base := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at::text, ''), version FROM product`

	var search string
	switch searchIn {
	case "description":
		search = `description ILIKE '%' || $1 || '%'`
	case "all":
		search = `(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')`
	default:
		search = `name ILIKE '%' || $1 || '%'`
	}

	rows, err := r.pool.Query(ctx, base+` WHERE `+search+` ORDER BY created_at`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func (r *ProductRepository) Statistics(ctx context.Context, dateFrom string, dateTo string) (domain.ModerationStats, error) {
	var stats domain.ModerationStats

	err := r.pool.QueryRow(ctx,
		`SELECT
			COUNT(*) FILTER (WHERE event = 'product_created'),
			COUNT(*) FILTER (WHERE event = 'product_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1::date AND created_at <= $2::date + interval '1 day'`,
		dateFrom, dateTo,
	).Scan(&stats.TotalCreated, &stats.TotalApproved, &stats.TotalRejected)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT COALESCE(payload->>'ModeratorID', ''),
			COUNT(*) FILTER (WHERE event = 'product_approved'),
			COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at >= $1::date AND created_at <= $2::date + interval '1 day'
		GROUP BY payload->>'ModeratorID'`,
		dateFrom, dateTo)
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

	return stats, rows.Err()
}

func (r *ProductRepository) CountRejections(ctx context.Context, productID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM event WHERE entry_id = $1 AND event = 'product_rejected'`, productID,
	).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *ProductRepository) ListPending(ctx context.Context, page uint64, limit uint64) ([]*domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at::text, ''), version FROM product WHERE status = 'pending' ORDER BY created_at`
	var args []interface{}

	if limit > 0 {
		args = append(args, limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))

		if page > 1 {
			args = append(args, (page-1)*limit)
			query += fmt.Sprintf(" OFFSET $%d", len(args))
		}
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func (r *ProductRepository) ListRejected(ctx context.Context) ([]*domain.Product, error) {
	return r.listByStatus(ctx, string(domain.ProductStatusRejected))
}

func (r *ProductRepository) List(ctx context.Context, status domain.ProductStatus, category string, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at::text, ''), version FROM product`
	var conditions []string
	var args []interface{}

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
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", len(args)))
	}
	if createdTo != "" {
		args = append(args, createdTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date + interval '1 day'", len(args)))
	}

	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	query += ` ORDER BY ` + orderClause(sortBy, sortOrder)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func orderClause(sortBy string, sortOrder string) string {
	field := "created_at"
	switch sortBy {
	case "price":
		field = "price"
	}

	direction := "ASC"
	if strings.EqualFold(sortOrder, "desc") {
		direction = "DESC"
	}

	return field + " " + direction
}

func (r *ProductRepository) listByStatus(ctx context.Context, status string) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), created_at::text, COALESCE(updated_at::text, ''), version FROM product WHERE status = $1 ORDER BY created_at`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func scanProduct(row pgx.Row) (*domain.Product, error) {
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
		approveReason   string
		rejectionReason string
		createdAt       string
		updatedAt       string
		version         int64
	)
	if err := row.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStock, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt, &version); err != nil {
		return nil, err
	}

	return domain.LoadProduct(id, name, userID, category, description, price, quantity, lowStock, domain.ProductStatus(status), domain.ProductApproveReason(approveReason), domain.ProductRejectionReason(rejectionReason), createdAt, updatedAt, version)
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, event := range product.EventList() {
		switch event.Payload().(type) {
		case domain.ProductUpdated:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1 WHERE id = $5 AND version = $6`,
				product.Name(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductExtendedUpdated:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET name = $1, category = $2, price = $3, quantity = $4, description = $5, status = $6, approve_reason = $7, rejection_reason = $8, version = version + 1 WHERE id = $9 AND version = $10`,
				product.Name(), product.Category(), product.Price(), product.Quantity(), product.Description(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductApproved:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, approve_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
				string(product.Status()), string(product.ApproveReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductRejected:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, rejection_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
				string(product.Status()), string(product.RejectionReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductDeleted:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
				string(product.Status()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductRestored:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, approve_reason = $2, rejection_reason = $3, version = version + 1 WHERE id = $4 AND version = $5`,
				string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductPriceChanged:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET price = $1, status = $2, approve_reason = $3, rejection_reason = $4, version = version + 1 WHERE id = $5 AND version = $6`,
				product.Price(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductQuantityChanged:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET quantity = $1, version = version + 1 WHERE id = $2 AND version = $3`,
				product.Quantity(), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductBlocked:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
				string(product.Status()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		case domain.ProductUnblocked:
			ct, err := tx.Exec(ctx,
				`UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
				string(product.Status()), product.ID(), event.Version()-1,
			)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return domain.ErrProductAlreadyChanged
			}
		}

		eventPayload, err := json.Marshal(event.Payload())
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), product.ID(), eventName(event.Payload()), eventPayload,
		)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	product.CleanEventList()

	return nil
}

func eventName(payload interface{}) string {
	switch payload.(type) {
	case domain.ProductCreated:
		return string(domain.EventProductCreated)
	case domain.ProductUpdated:
		return string(domain.EventProductUpdated)
	case domain.ProductExtendedUpdated:
		return string(domain.EventProductUpdated)
	case domain.ProductApproved:
		return string(domain.EventProductApproved)
	case domain.ProductRejected:
		return string(domain.EventProductRejected)
	case domain.ProductAutoApproved:
		return string(domain.EventProductAutoApproved)
	case domain.ProductDeleted:
		return string(domain.EventProductDeleted)
	case domain.ProductRestored:
		return string(domain.EventProductRestored)
	case domain.ProductPriceChanged:
		return string(domain.EventProductPriceChanged)
	case domain.ProductQuantityChanged:
		return string(domain.EventProductQuantityChanged)
	case domain.ProductBlocked:
		return string(domain.EventProductBlocked)
	case domain.ProductUnblocked:
		return string(domain.EventProductUnblocked)
	default:
		return ""
	}
}

func (r *ProductRepository) History(ctx context.Context, productID string, eventType domain.ProductEvent, dateFrom string, dateTo string) ([]domain.HistoryRow, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	var args []interface{} = []interface{}{productID}

	if eventType != "" {
		args = append(args, string(eventType))
		query += fmt.Sprintf(" AND event = $%d", len(args))
	}
	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d::date", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d::date + interval '1 day'", len(args))
	}

	query += ` ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []domain.HistoryRow
	for rows.Next() {
		var (
			id        string
			eventType string
			payload   []byte
		)
		if err := rows.Scan(&id, &eventType, &payload); err != nil {
			return nil, err
		}

		row, err := parseHistoryRow(eventType, payload)
		if err != nil {
			return nil, err
		}
		if domain.ProductEvent(eventType) != domain.EventProductQuantityChanged &&
			domain.ProductEvent(eventType) != domain.EventProductPriceChanged {
			row.ID = id
		}
		history = append(history, row)
	}

	return history, rows.Err()
}

func parseHistoryRow(eventType string, payload []byte) (domain.HistoryRow, error) {
	row := domain.HistoryRow{EventType: domain.ProductEvent(eventType)}

	switch row.EventType {
	case domain.EventProductCreated:
		var p domain.ProductCreated
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Name = p.Name
	case domain.EventProductUpdated:
		var p domain.ProductUpdated
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Name = p.Name
	case domain.EventProductApproved:
		var p domain.ProductApproved
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Name = p.Name
		row.ModeratorID = p.ModeratorID
		row.ApproveReason = p.ApproveReason
	case domain.EventProductRejected:
		var p domain.ProductRejected
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Name = p.Name
		row.ModeratorID = p.ModeratorID
		row.RejectionReason = p.RejectionReason
	case domain.EventProductAutoApproved:
		var p domain.ProductAutoApproved
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Name = p.Name
		row.ApproveReason = p.ApproveReason
	case domain.EventProductQuantityChanged:
		var p domain.ProductQuantityChanged
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Quantity = p.Quantity
	case domain.EventProductPriceChanged:
		var p domain.ProductPriceChanged
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Price = p.Price
	case domain.EventProductBlocked:
		var p domain.ProductBlocked
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.ModeratorID = p.ModeratorID
		row.Reason = p.Reason
	case domain.EventProductDeleted:
		var p domain.ProductDeleted
		if err := json.Unmarshal(payload, &p); err != nil {
			return row, err
		}
		row.Reason = p.Reason
	}

	return row, nil
}
