package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"architecture-bricks/app/products/domain"
	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	version "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*ProductRepository)(nil)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product, idempotencyKey string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if idempotencyKey != "" {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, idempotencyKey).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return tx.Commit(ctx)
		}
	}

	id := product.ID().String()

	var idempotencyValue interface{}
	if idempotencyKey != "" {
		idempotencyValue = idempotencyKey
	}

	_, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, status, approve_reason, category, price, quantity, description, version, idempotency_key, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())`,
		id, product.Name().String(), product.UserID().String(), product.Status().String(), product.ApproveReason().String(), product.Category().String(), product.Price().Value(), product.Quantity().Value(), product.Description().String(), product.Version().Value(), idempotencyValue)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrProductAlreadyExists
		}

		return err
	}

	for _, event := range product.EventList() {
		payload, err := json.Marshal(event.Payload())
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1,$2,$3,$4, clock_timestamp())`,
			uuid.NewString(), id, eventName(event.Payload()), payload)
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
	case domain.EventProductCreated:
		return domain.EventTypeProductCreated
	case domain.EventProductUpdated:
		return domain.EventTypeProductUpdated
	case domain.EventProductApproved:
		return domain.EventTypeProductApproved
	case domain.EventProductRejected:
		return domain.EventTypeProductRejected
	case domain.EventProductAutoApproved:
		return domain.EventTypeProductAutoApproved
	case domain.EventProductDeleted:
		return domain.EventTypeProductDeleted
	case domain.EventProductRestored:
		return domain.EventTypeProductRestored
	case domain.EventProductPriceChanged:
		return domain.EventTypeProductPriceChanged
	case domain.EventProductQuantityChanged:
		return domain.EventTypeProductQuantityChanged
	case domain.EventProductBlocked:
		return domain.EventTypeProductBlocked
	case domain.EventProductUnblocked:
		return domain.EventTypeProductUnblocked
	default:
		return ""
	}
}

// Save сохраняет изменения агрегата с оптимистичной блокировкой по версии.
func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if len(product.EventList()) == 0 {
		return errors.New("no events to save")
	}

	oldVersion := product.EventList()[0].Version().Value() - 1
	newVersion := product.Version().Value()
	tag, err := tx.Exec(ctx, `UPDATE product SET name=$1, status=$2, approve_reason=$3, rejection_reason=$4, price=$5, quantity=$6, updated_at=NOW(), version=$9 WHERE id=$7 AND version=$8`,
		product.Name().String(), product.Status().String(), product.ApproveReason().String(), product.RejectionReason().String(), product.Price().Value(), product.Quantity().Value(), product.ID().String(), oldVersion, newVersion)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	for _, event := range product.EventList() {
		payload, err := json.Marshal(event.Payload())
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1,$2,$3,$4, clock_timestamp())`,
			uuid.NewString(), product.ID().String(), eventName(event.Payload()), payload)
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

// Load восстанавливает агрегат товара, применяя его бизнес-события из хранилища.
func (r *ProductRepository) Load(ctx context.Context, id domain.ProductID) (*domain.Product, error) {
	rows, err := r.pool.Query(ctx, `SELECT event, payload FROM event WHERE entry_id = $1 ORDER BY created_at ASC, id ASC`, id.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	product := domain.NewProduct(id)
	found := false

	for rows.Next() {
		found = true

		var eventType string
		var payload []byte
		if err := rows.Scan(&eventType, &payload); err != nil {
			return nil, err
		}

		event, err := r.decodeEvent(eventType, payload, product.Version())
		if err != nil {
			return nil, err
		}

		product.AddAndApplyEvent(event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if !found {
		return nil, domain.ErrProductNotFound
	}

	product.CleanEventList()

	return product, nil
}

// Pending возвращает товары, ожидающие модерации, с поддержкой пагинации.
func (r *ProductRepository) Pending(ctx context.Context, page uint64, limit uint64) ([]*domain.Product, error) {
	query := `SELECT ` + productSelectColumns + ` FROM product WHERE status = $1 ORDER BY created_at ASC, id ASC`
	args := []interface{}{string(domain.StatusPending)}

	if limit > 0 {
		args = append(args, limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if limit > 0 && page > 0 {
		args = append(args, (page-1)*limit)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	return r.queryProducts(ctx, query, args...)
}

// Rejected возвращает отклонённые товары.
func (r *ProductRepository) Rejected(ctx context.Context) ([]*domain.Product, error) {
	return r.listByStatus(ctx, domain.StatusRejected, "", 0, 0, "", "", "", "")
}

// List возвращает товары, опционально отфильтрованные и отсортированные.
func (r *ProductRepository) List(ctx context.Context, status domain.Status, category domain.Category, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
	return r.listByStatus(ctx, status, category, priceFrom, priceTo, sortBy, sortOrder, createdFrom, createdTo)
}

func (r *ProductRepository) listByStatus(ctx context.Context, status domain.Status, category domain.Category, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*domain.Product, error) {
	query := `SELECT ` + productSelectColumns + ` FROM product`
	var conditions []string
	var args []interface{}

	if status != "" {
		args = append(args, string(status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}

	if category != "" {
		args = append(args, string(category))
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
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)))
	}

	if createdTo != "" {
		args = append(args, createdTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy := "created_at ASC, id ASC"
	switch sortBy {
	case "price":
		direction := "ASC"
		if strings.EqualFold(sortOrder, "desc") {
			direction = "DESC"
		}
		orderBy = "price " + direction + ", id ASC"
	case "created_at":
		direction := "ASC"
		if strings.EqualFold(sortOrder, "desc") {
			direction = "DESC"
		}
		orderBy = "created_at " + direction + ", id ASC"
	}

	query += " ORDER BY " + orderBy

	return r.queryProducts(ctx, query, args...)
}

// queryProducts выполняет запрос выборки id и восстанавливает товары из таблицы product.
func (r *ProductRepository) queryProducts(ctx context.Context, query string, args ...interface{}) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product

	for rows.Next() {
		var id, name, userID, status, approveReason, rejectionReason, category, description string
		var price, quantity uint64
		var versionValue int
		if err := rows.Scan(&id, &name, &userID, &status, &approveReason, &rejectionReason, &category, &price, &quantity, &description, &versionValue); err != nil {
			return nil, err
		}

		productID, err := domain.NewProductID(id)
		if err != nil {
			return nil, err
		}
		productName, err := domain.NewName(name)
		if err != nil {
			return nil, err
		}
		productUserID, err := domain.NewUserID(userID)
		if err != nil {
			return nil, err
		}
		ver, err := version.NewVersion(versionValue)
		if err != nil {
			return nil, err
		}

		products = append(products, domain.RestoreProduct(
			productID, productName, productUserID,
			domain.Category(category), domain.NewPrice(price), domain.NewQuantity(quantity),
			domain.Description(description), domain.Status(status),
			domain.ApproveReason(approveReason), domain.RejectionReason(rejectionReason), ver,
		))
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

const productSelectColumns = `id, name, user_id, status, COALESCE(approve_reason,''), COALESCE(rejection_reason,''), category, price, quantity, description, version`

// Search возвращает товары, название или описание которых содержит переданную строку.
func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]*domain.Product, error) {
	condition := "name ILIKE '%' || $1 || '%'"
	switch searchIn {
	case "description":
		condition = "description ILIKE '%' || $1 || '%'"
	case "all":
		condition = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
	}

	return r.queryProducts(ctx, `SELECT `+productSelectColumns+` FROM product WHERE `+condition+` ORDER BY created_at ASC, id ASC`, query)
}

// ModerationStats возвращает количество созданных, одобренных и отклонённых товаров за период с разбивкой по модераторам.
func (r *ProductRepository) ModerationStats(ctx context.Context, dateFrom string, dateTo string) (uint64, uint64, uint64, []domain.ModeratorStat, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE event = $1),
			COUNT(*) FILTER (WHERE event = $2),
			COUNT(*) FILTER (WHERE event = $3)
		FROM event`
	var conditions []string
	var args []interface{} = []interface{}{
		domain.EventTypeProductCreated,
		domain.EventTypeProductApproved,
		domain.EventTypeProductRejected,
	}

	if dateFrom != "" {
		args = append(args, dateFrom)
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", len(args)))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var created, approved, rejected uint64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&created, &approved, &rejected); err != nil {
		return 0, 0, 0, nil, err
	}

	byModerator, err := r.moderatorBreakdown(ctx, dateFrom, dateTo)
	if err != nil {
		return 0, 0, 0, nil, err
	}

	return created, approved, rejected, byModerator, nil
}

func (r *ProductRepository) moderatorBreakdown(ctx context.Context, dateFrom string, dateTo string) ([]domain.ModeratorStat, error) {
	query := `
		SELECT payload->>'ModeratorID',
			COUNT(*) FILTER (WHERE event = $1),
			COUNT(*) FILTER (WHERE event = $2)
		FROM event
		WHERE event IN ($1, $2) AND payload->>'ModeratorID' <> ''`
	var args []interface{} = []interface{}{domain.EventTypeProductApproved, domain.EventTypeProductRejected}

	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}

	query += " GROUP BY payload->>'ModeratorID'"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []domain.ModeratorStat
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

// Timestamps возвращает дату создания и последнего изменения товара.
func (r *ProductRepository) Timestamps(ctx context.Context, id domain.ProductID) (string, string, error) {
	var createdAt, updatedAt *time.Time
	err := r.pool.QueryRow(ctx, `SELECT created_at, updated_at FROM product WHERE id = $1`, id.String()).Scan(&createdAt, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", domain.ErrProductNotFound
	}
	if err != nil {
		return "", "", err
	}

	created := ""
	if createdAt != nil {
		created = createdAt.UTC().Format(time.RFC3339)
	}
	updated := ""
	if updatedAt != nil {
		updated = updatedAt.UTC().Format(time.RFC3339)
	}

	return created, updated, nil
}

// Events возвращает все бизнес-события товара в порядке возникновения.
func (r *ProductRepository) Events(ctx context.Context, id domain.ProductID, dateFrom string, dateTo string) ([]domain.EventRecord, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	args := []interface{}{id.String()}

	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}

	query += " ORDER BY created_at ASC, id ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []domain.EventRecord
	current := version.NewInitialVersion()

	for rows.Next() {
		var recordID string
		var eventType string
		var payload []byte
		if err := rows.Scan(&recordID, &eventType, &payload); err != nil {
			return nil, err
		}

		event, err := r.decodeEvent(eventType, payload, current)
		if err != nil {
			return nil, err
		}

		records = append(records, domain.EventRecord{ID: recordID, Event: event})
		current = current.Next()
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

func (r *ProductRepository) decodeEvent(eventType string, payload []byte, version version.Version) (businessevents.Event, error) {
	switch eventType {
	case domain.EventTypeProductCreated:
		var event domain.EventProductCreated
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductUpdated:
		var event domain.EventProductUpdated
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductApproved:
		var event domain.EventProductApproved
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductRejected:
		var event domain.EventProductRejected
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductAutoApproved:
		var event domain.EventProductAutoApproved
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductDeleted:
		var event domain.EventProductDeleted
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductRestored:
		var event domain.EventProductRestored
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductPriceChanged:
		var event domain.EventProductPriceChanged
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductQuantityChanged:
		var event domain.EventProductQuantityChanged
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductBlocked:
		var event domain.EventProductBlocked
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	case domain.EventTypeProductUnblocked:
		var event domain.EventProductUnblocked
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	default:
		return businessevents.Event{}, errors.New("unknown event type")
	}
}
