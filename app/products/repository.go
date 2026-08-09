package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"architecture-bricks/app/products/domain"
)

var _ domain.Repository = (*Repository)(nil)

// Repository — реализация интерфейса domain.Repository поверх PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository создаёт репозиторий и открывает пул подключений к БД.
func NewRepository(ctx context.Context, databaseURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	return &Repository{pool: pool}, nil
}

// Load загружает текущее состояние агрегата из БД по идентификатору.
func (r *Repository) Load(ctx context.Context, entity *domain.Product) error {
	const query = `SELECT name, user_id, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), COALESCE(created_at::text, ''), COALESCE(updated_at::text, created_at::text), version FROM product WHERE id = $1`

	var name, userID, category, description, status, approveReason, rejectionReason, createdAt, updatedAt string
	var price, quantity uint64
	var version int64
	err := r.pool.QueryRow(ctx, query, entity.ID()).Scan(&name, &userID, &category, &description, &price, &quantity, &status, &approveReason, &rejectionReason, &createdAt, &updatedAt, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}
	if err != nil {
		return err
	}

	entity.Restore(name, userID, category, description, price, quantity, status, approveReason, rejectionReason, createdAt, updatedAt, version)

	rejectCount, err := r.countRejectEvents(ctx, entity.ID())
	if err != nil {
		return err
	}
	entity.SetRejectCount(rejectCount)

	return nil
}

func (r *Repository) countRejectEvents(ctx context.Context, productID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM event WHERE entry_id = $1 AND event = 'product_rejected'`,
		productID,
	).Scan(&count)
	return count, err
}

// Save сохраняет агрегат, разбирая накопленные бизнес-события, затем чистит
// их список.
func (r *Repository) Save(ctx context.Context, entity *domain.Product) error {
	for _, event := range entity.EventList() {
		version := event.Version()
		switch event.Payload().(type) {
		case domain.ProductCreated:
			if err := r.createProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductUpdated:
			if err := r.updateProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductApproved:
			if err := r.approveProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductRejected:
			if err := r.rejectProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductAutoApproved:
			if err := r.autoApproveProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductDeleted:
			if err := r.deleteProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductRestored:
			if err := r.restoreProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductPriceChanged:
			if err := r.updateProductPrice(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductQuantityChanged:
			if err := r.updateProductQuantity(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductBlocked:
			if err := r.blockProduct(ctx, entity, version); err != nil {
				return err
			}
		case domain.ProductUnblocked:
			if err := r.unblockProduct(ctx, entity, version); err != nil {
				return err
			}
		}
	}

	entity.CleanEventList()

	return nil
}

// History возвращает историю событий товара, опционально фильтруя по типу
// и диапазону дат.
func (r *Repository) History(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]domain.HistoryItem, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	args := []interface{}{productID}
	if eventType != "" {
		query += fmt.Sprintf(` AND event = $%d`, len(args)+1)
		args = append(args, eventType)
	}
	if dateFrom != "" {
		query += fmt.Sprintf(` AND created_at >= $%d::timestamptz`, len(args)+1)
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		query += fmt.Sprintf(` AND created_at <= $%d::timestamptz`, len(args)+1)
		args = append(args, dateTo)
	}
	query += ` ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.HistoryItem
	for rows.Next() {
		var id, eventName string
		var payloadBytes []byte
		if err := rows.Scan(&id, &eventName, &payloadBytes); err != nil {
			return nil, err
		}

		var payload struct {
			Name            string
			ModeratorID     string
			ApproveReason   string
			RejectionReason string
			Price           uint64
			Quantity        uint64
			Reason          string
		}
		_ = json.Unmarshal(payloadBytes, &payload)

		itemID := id
		if eventName == "product_quantity_changed" || eventName == "product_price_changed" {
			itemID = ""
		}

		items = append(items, domain.HistoryItem{
			ID:              itemID,
			Event:           eventName,
			ModeratorID:     payload.ModeratorID,
			Name:            payload.Name,
			ApproveReason:   payload.ApproveReason,
			RejectionReason: payload.RejectionReason,
			Price:           payload.Price,
			Quantity:        payload.Quantity,
			Reason:          payload.Reason,
		})
	}

	return items, rows.Err()
}

func (r *Repository) updateProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET name = $1, category = $2, description = $3,
		price = $4, quantity = $5, status = $6, approve_reason = $7,
		rejection_reason = $8, version = version + 1 WHERE id = $9 AND version = $10`

	cmd, err := r.pool.Exec(ctx, query,
		entity.Name(),
		entity.Category(),
		entity.Description(),
		entity.Price(),
		entity.Quantity(),
		entity.Status(),
		entity.ApproveReason(),
		entity.RejectionReason(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_updated", struct {
		Name string
	}{Name: entity.Name()})
}

func (r *Repository) approveProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'approved', approve_reason = $1,
		version = version + 1 WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ApproveReason(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_approved", struct {
		Name          string
		ModeratorID   string
		ApproveReason string
	}{Name: entity.Name(), ModeratorID: entity.ModeratorID(), ApproveReason: entity.ApproveReason()})
}

func (r *Repository) rejectProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'rejected', rejection_reason = $1,
		version = version + 1 WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.RejectionReason(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_rejected", struct {
		Name            string
		ModeratorID     string
		RejectionReason string
	}{Name: entity.Name(), ModeratorID: entity.ModeratorID(), RejectionReason: entity.RejectionReason()})
}

func (r *Repository) autoApproveProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'approved', approve_reason = $1,
		version = version + 1 WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ApproveReason(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_auto_approved", struct {
		Name          string
		ApproveReason string
	}{Name: entity.Name(), ApproveReason: entity.ApproveReason()})
}

func (r *Repository) deleteProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'deleted', deleted_at = NOW(),
		version = version + 1 WHERE id = $1 AND version = $2`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_deleted", struct {
		Reason string
	}{Reason: entity.Reason()})
}

func (r *Repository) restoreProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'pending', approve_reason = NULL,
		rejection_reason = NULL, deleted_at = NULL, version = version + 1
		WHERE id = $1 AND version = $2`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_restored", struct{}{})
}

func (r *Repository) updateProductPrice(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET price = $1, status = $2, approve_reason = $3,
		rejection_reason = $4, version = version + 1 WHERE id = $5 AND version = $6`

	cmd, err := r.pool.Exec(ctx, query,
		entity.Price(),
		entity.Status(),
		entity.ApproveReason(),
		entity.RejectionReason(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_price_changed", struct {
		Price uint64
	}{Price: entity.Price()})
}

func (r *Repository) updateProductQuantity(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET quantity = $1, version = version + 1
		WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.Quantity(),
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_quantity_changed", struct {
		Quantity uint64
	}{Quantity: entity.Quantity()})
}

func (r *Repository) blockProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'blocked', blocked_at = NOW(),
		version = version + 1 WHERE id = $1 AND version = $2`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_blocked", struct {
		ModeratorID string
		Reason      string
	}{ModeratorID: entity.ModeratorID(), Reason: entity.Reason()})
}

func (r *Repository) unblockProduct(ctx context.Context, entity *domain.Product, version int64) error {
	const query = `UPDATE product SET status = 'pending', approve_reason = NULL,
		rejection_reason = NULL, blocked_at = NULL, version = version + 1
		WHERE id = $1 AND version = $2`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ID(),
		version-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return r.insertEvent(ctx, entity.ID(), "product_unblocked", struct{}{})
}

func (r *Repository) createProduct(ctx context.Context, entity *domain.Product, version int64) error {
	if key := entity.IdempotencyKey(); key != "" {
		var exists bool
		if err := r.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`,
			key,
		).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return nil
		}
	}

	const query = `INSERT INTO product (id, name, user_id, category, description, price, quantity, idempotency_key, status, version)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', $9)`

	var idempotencyKey interface{}
	if k := entity.IdempotencyKey(); k != "" {
		idempotencyKey = k
	}

	_, err := r.pool.Exec(ctx, query,
		entity.ID(),
		entity.Name(),
		entity.UserID(),
		entity.Category(),
		entity.Description(),
		entity.Price(),
		entity.Quantity(),
		idempotencyKey,
		version,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrProductAlreadyExists
		}

		return err
	}

	return r.insertEvent(ctx, entity.ID(), "product_created", struct {
		Name   string
		UserID string
	}{Name: entity.Name(), UserID: entity.UserID()})
}

// Pending возвращает товары, ожидающие модерации, с пагинацией.
func (r *Repository) Pending(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
	return r.listByStatus(ctx, "pending", page, limit)
}

// Rejected возвращает отклонённые товары, с пагинацией.
func (r *Repository) Rejected(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
	return r.listByStatus(ctx, "rejected", page, limit)
}

// List возвращает товары, опционально фильтруя по статусу, категории,
// диапазону цен, дате создания и сортировке.
func (r *Repository) List(ctx context.Context, status, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
		FROM product`
	args := []interface{}{}
	conditions := []string{}
	if status != "" {
		conditions = append(conditions, fmt.Sprintf(`status = $%d`, len(args)+1))
		args = append(args, status)
	}
	if category != "" {
		conditions = append(conditions, fmt.Sprintf(`category = $%d`, len(args)+1))
		args = append(args, category)
	}
	if priceFrom > 0 {
		conditions = append(conditions, fmt.Sprintf(`price >= $%d`, len(args)+1))
		args = append(args, priceFrom)
	}
	if priceTo > 0 {
		conditions = append(conditions, fmt.Sprintf(`price <= $%d`, len(args)+1))
		args = append(args, priceTo)
	}
	if createdFrom != "" {
		conditions = append(conditions, fmt.Sprintf(`created_at >= $%d::timestamptz`, len(args)+1))
		args = append(args, createdFrom)
	}
	if createdTo != "" {
		conditions = append(conditions, fmt.Sprintf(`created_at <= $%d::timestamptz`, len(args)+1))
		args = append(args, createdTo)
	}
	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	query += ` ORDER BY `
	if sortBy == "price" {
		query += "price " + sortDirection(sortOrder)
	} else if sortBy == "created_at" {
		query += "created_at " + sortDirection(sortOrder)
	} else {
		query += "created_at ASC"
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

func sortDirection(order string) string {
	if order == "desc" {
		return "DESC"
	}
	return "ASC"
}

// Search возвращает товары, у которых название или описание содержат query.
func (r *Repository) Search(ctx context.Context, query, searchIn string) ([]domain.Product, error) {
	var where string
	switch searchIn {
	case "description":
		where = `description ILIKE $1`
	case "all":
		where = `(name ILIKE $1 OR description ILIKE $1)`
	default:
		where = `name ILIKE $1`
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, user_id, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
		FROM product WHERE `+where+` ORDER BY created_at ASC`,
		"%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

func (r *Repository) scanProducts(rows pgx.Rows) ([]domain.Product, error) {
	var products []domain.Product
	for rows.Next() {
		var id, name, userID, category, description, status, approveReason, rejectionReason string
		var price, quantity uint64
		var version int64
		if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &status, &approveReason, &rejectionReason, &version); err != nil {
			return nil, err
		}

		p, err := domain.NewProduct(id)
		if err != nil {
			return nil, err
		}
		p.Restore(name, userID, category, description, price, quantity, status, approveReason, rejectionReason, "", "", version)
		products = append(products, *p)
	}

	return products, rows.Err()
}

func (r *Repository) listByStatus(ctx context.Context, status string, page, limit uint64) ([]domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version
		FROM product`
	args := []interface{}{}
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY created_at ASC`

	if limit > 0 {
		offset := uint64(0)
		if page > 0 {
			offset = (page - 1) * limit
		}
		query += fmt.Sprintf(` LIMIT %d OFFSET %d`, limit, offset)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

// Statistics возвращает статистику модерации за период.
func (r *Repository) Statistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
	const query = `SELECT
		COUNT(*) FILTER (WHERE event = 'product_created'),
		COUNT(*) FILTER (WHERE event IN ('product_approved', 'product_auto_approved')),
		COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event WHERE created_at BETWEEN $1::timestamptz AND $2::timestamptz`

	var created, approved, rejected uint64
	err := r.pool.QueryRow(ctx, query, dateFrom, dateTo).Scan(&created, &approved, &rejected)
	if err != nil {
		return domain.ModerationStats{}, err
	}

	return domain.ModerationStats{
		TotalCreated:  created,
		TotalApproved: approved,
		TotalRejected: rejected,
		ByModerator:   r.moderatorStats(ctx, dateFrom, dateTo),
	}, nil
}

func (r *Repository) moderatorStats(ctx context.Context, dateFrom, dateTo string) []domain.ModeratorStat {
	const query = `SELECT payload->>'ModeratorID',
		COUNT(*) FILTER (WHERE event = 'product_approved'),
		COUNT(*) FILTER (WHERE event = 'product_rejected')
		FROM event
		WHERE created_at BETWEEN $1::timestamptz AND $2::timestamptz
			AND payload->>'ModeratorID' IS NOT NULL
			AND event IN ('product_approved', 'product_rejected')
		GROUP BY payload->>'ModeratorID'`

	rows, err := r.pool.Query(ctx, query, dateFrom, dateTo)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var stats []domain.ModeratorStat
	for rows.Next() {
		var moderatorID string
		var approved, rejected uint64
		if err := rows.Scan(&moderatorID, &approved, &rejected); err != nil {
			return nil
		}
		stats = append(stats, domain.ModeratorStat{
			ModeratorID:   moderatorID,
			TotalApproved: approved,
			TotalRejected: rejected,
		})
	}

	return stats
}

func (r *Repository) insertEvent(ctx context.Context, productID, eventName string, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(),
		productID,
		eventName,
		payloadBytes,
	)

	return err
}
