package products

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"architecture-bricks/app/products/domain"
	pkgdomain "architecture-bricks/pkg/optimistic-locking/business-events/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	pool *pgxpool.Pool
}

var _ domain.Repository = (*postgresRepository)(nil)

func (r *postgresRepository) Save(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if product.Persisted() {
		expectedVersion := product.Version() - int64(len(product.EventList()))

		tag, err := tx.Exec(ctx, `UPDATE product SET name=$1, category=$2, description=$3, price=$4, quantity=$5, low_stock_threshold=$6, status=$7, approve_reason=$8, rejection_reason=$9, version=$10 WHERE id=$11 AND version=$12`,
			product.Name(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), string(product.Status()), string(product.ApproveReason()), string(product.RejectionReason()), product.Version(), product.ID(), expectedVersion)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrProductAlreadyChanged
		}
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, category, description, price, quantity, low_stock_threshold, status, version, idempotency_key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			product.ID(), product.Name(), product.UserID(), product.Category(), product.Description(), product.Price(), product.Quantity(), product.LowStockThreshold(), string(product.Status()), product.Version(), nullableKey(product.IdempotencyKey()))
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return domain.ErrProductAlreadyExists
			}
			return err
		}
	}

	for _, event := range product.EventList() {
		payload, err := json.Marshal(event.Payload())
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload, created_at) VALUES ($1, $2, $3, $4, clock_timestamp())`,
			uuid.NewString(), product.ID(), eventName(event.Payload()), payload)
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

func (r *postgresRepository) Load(ctx context.Context, product *domain.Product) error {
	rows, err := r.pool.Query(ctx, `SELECT event, payload FROM event WHERE entry_id = $1 ORDER BY created_at ASC`, product.ID())
	if err != nil {
		return err
	}
	defer rows.Close()

	found := false
	version := int64(0)
	for rows.Next() {
		found = true
		version++

		var eventType string
		var payload []byte
		if err := rows.Scan(&eventType, &payload); err != nil {
			return err
		}

		switch eventType {
		case domain.EventProductCreated:
			var created domain.ProductCreated
			if err := json.Unmarshal(payload, &created); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, created))
		case domain.EventProductUpdated:
			var updated domain.ProductNameUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, updated))
		case domain.EventProductApproved:
			var approved domain.ProductApproved
			if err := json.Unmarshal(payload, &approved); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, approved))
		case domain.EventProductRejected:
			var rejected domain.ProductRejected
			if err := json.Unmarshal(payload, &rejected); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, rejected))
		case domain.EventProductAutoRejected:
			var auto domain.ProductAutoRejected
			if err := json.Unmarshal(payload, &auto); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, auto))
		case domain.EventProductAutoApproved:
			var auto domain.ProductAutoApproved
			if err := json.Unmarshal(payload, &auto); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, auto))
		case domain.EventProductDeleted:
			var deleted domain.ProductDeleted
			if err := json.Unmarshal(payload, &deleted); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, deleted))
		case domain.EventProductRestored:
			var restored domain.ProductRestored
			if err := json.Unmarshal(payload, &restored); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, restored))
		case domain.EventProductPriceChanged:
			var updated domain.ProductPriceUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, updated))
		case domain.EventProductQuantityChanged:
			var updated domain.ProductQuantityUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, updated))
		case domain.EventProductBlocked:
			var blocked domain.ProductBlocked
			if err := json.Unmarshal(payload, &blocked); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, blocked))
		case domain.EventProductUnblocked:
			var unblocked domain.ProductUnblocked
			if err := json.Unmarshal(payload, &unblocked); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, unblocked))
		case domain.EventProductCategoryChanged:
			var updated domain.ProductCategoryUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, updated))
		case domain.EventProductDescriptionChanged:
			var updated domain.ProductDescriptionUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return err
			}
			product.AddAndApplyEvent(pkgdomain.NewEvent(version, updated))
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if !found {
		return domain.ErrProductNotFound
	}

	product.MarkPersisted()
	product.CleanEventList()

	return nil
}

func (r *postgresRepository) LoadHistory(ctx context.Context, productID, eventType, dateFrom, dateTo string) ([]domain.ProductHistoryItem, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	args := []interface{}{productID}
	nextArg := 2
	if eventType != "" {
		query += ` AND event = $` + strconv.Itoa(nextArg)
		args = append(args, eventType)
		nextArg++
	}
	if dateFrom != "" {
		query += ` AND created_at >= $` + strconv.Itoa(nextArg) + `::timestamptz`
		args = append(args, dateFrom)
		nextArg++
	}
	if dateTo != "" {
		query += ` AND created_at <= $` + strconv.Itoa(nextArg) + `::timestamptz`
		args = append(args, dateTo)
	}
	query += ` ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.ProductHistoryItem
	name := ""
	for rows.Next() {
		var eventID string
		var eventType string
		var payload []byte
		if err := rows.Scan(&eventID, &eventType, &payload); err != nil {
			return nil, err
		}

		item := domain.ProductHistoryItem{ID: eventID, Event: eventType}
		switch eventType {
		case domain.EventProductCreated:
			var created domain.ProductCreated
			if err := json.Unmarshal(payload, &created); err != nil {
				return nil, err
			}
			name = created.Name
			item.Name = name
		case domain.EventProductUpdated:
			var updated domain.ProductNameUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return nil, err
			}
			name = updated.Name
			item.Name = name
		case domain.EventProductApproved:
			var approved domain.ProductApproved
			if err := json.Unmarshal(payload, &approved); err != nil {
				return nil, err
			}
			item.ModeratorID = approved.ModeratorID
			item.Name = name
			item.ApproveReason = approved.ApproveReason
		case domain.EventProductAutoApproved:
			var auto domain.ProductAutoApproved
			if err := json.Unmarshal(payload, &auto); err != nil {
				return nil, err
			}
			item.Name = name
			item.ApproveReason = auto.ApproveReason
		case domain.EventProductRejected:
			var rejected domain.ProductRejected
			if err := json.Unmarshal(payload, &rejected); err != nil {
				return nil, err
			}
			item.ModeratorID = rejected.ModeratorID
			item.Name = name
			item.RejectionReason = rejected.RejectionReason
		case domain.EventProductPriceChanged:
			var updated domain.ProductPriceUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return nil, err
			}
			item.ID = ""
			item.Price = updated.Price
		case domain.EventProductQuantityChanged:
			var updated domain.ProductQuantityUpdated
			if err := json.Unmarshal(payload, &updated); err != nil {
				return nil, err
			}
			item.ID = ""
			item.Quantity = updated.Quantity
		case domain.EventProductBlocked:
			var blocked domain.ProductBlocked
			if err := json.Unmarshal(payload, &blocked); err != nil {
				return nil, err
			}
			item.Name = name
			item.Reason = blocked.Reason
		case domain.EventProductDeleted:
			var deleted domain.ProductDeleted
			if err := json.Unmarshal(payload, &deleted); err != nil {
				return nil, err
			}
			item.Name = name
			item.Reason = deleted.Reason
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *postgresRepository) Pending(ctx context.Context, page, limit uint64) ([]domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status FROM product WHERE status = $1`
	args := []interface{}{string(domain.StatusPending)}
	if limit > 0 {
		query += ` ORDER BY created_at LIMIT $2 OFFSET $3`
		args = append(args, limit, (page-1)*limit)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var id, name, userID, category, description, status string
		var price, quantity, lowStockThreshold uint64
		if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &status); err != nil {
			return nil, err
		}

		product, err := domain.NewProduct(id)
		if err != nil {
			return nil, err
		}
		product.RestoreState(name, userID, category, description, price, quantity, lowStockThreshold, domain.ProductStatus(status), "", "", 1)
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *postgresRepository) Rejected(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, rejection_reason FROM product WHERE status = $1`, string(domain.StatusRejected))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var id, name, userID, category, description, status, rejectionReason string
		var price, quantity, lowStockThreshold uint64
		if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &status, &rejectionReason); err != nil {
			return nil, err
		}

		product, err := domain.NewProduct(id)
		if err != nil {
			return nil, err
		}
		product.RestoreState(name, userID, category, description, price, quantity, lowStockThreshold, domain.ProductStatus(status), "", domain.ProductRejectionReason(rejectionReason), 1)
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *postgresRepository) List(ctx context.Context, status domain.ProductStatus, category string, priceFrom, priceTo uint64, sortBy, sortOrder, createdFrom, createdTo string) ([]domain.Product, error) {
	query := `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason FROM product`
	conditions := []string{}
	args := []interface{}{}
	if status != "" {
		args = append(args, string(status))
		conditions = append(conditions, "status = $"+strconv.Itoa(len(args)))
	}
	if category != "" {
		args = append(args, category)
		conditions = append(conditions, "category = $"+strconv.Itoa(len(args)))
	}
	if priceFrom > 0 {
		args = append(args, priceFrom)
		conditions = append(conditions, "price >= $"+strconv.Itoa(len(args)))
	}
	if priceTo > 0 {
		args = append(args, priceTo)
		conditions = append(conditions, "price <= $"+strconv.Itoa(len(args)))
	}
	if createdFrom != "" {
		args = append(args, createdFrom)
		conditions = append(conditions, "created_at >= $"+strconv.Itoa(len(args))+"::timestamptz")
	}
	if createdTo != "" {
		args = append(args, createdTo)
		conditions = append(conditions, "created_at <= $"+strconv.Itoa(len(args))+"::timestamptz")
	}
	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	orderColumn := "created_at"
	switch sortBy {
	case "price":
		orderColumn = "price"
	case "created_at":
		orderColumn = "created_at"
	}
	direction := "ASC"
	if sortOrder == "desc" {
		direction = "DESC"
	}
	query += ` ORDER BY ` + orderColumn + ` ` + direction

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var id, name, userID, category, statusStr string
		var price, quantity, lowStockThreshold uint64
		var approveReason, rejectionReason *string
		var description string
		if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &statusStr, &approveReason, &rejectionReason); err != nil {
			return nil, err
		}

		product, err := domain.NewProduct(id)
		if err != nil {
			return nil, err
		}
		product.RestoreState(name, userID, category, description, price, quantity, lowStockThreshold, domain.ProductStatus(statusStr), domain.ProductApproveReason(deref(approveReason)), domain.ProductRejectionReason(deref(rejectionReason)), 1)
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (r *postgresRepository) Search(ctx context.Context, query, searchIn string) ([]domain.Product, error) {
	like := "'%' || $1 || '%'"
	where := ""
	switch searchIn {
	case "description":
		where = "description ILIKE " + like
	case "all":
		where = "(name ILIKE " + like + " OR description ILIKE " + like + ")"
	default:
		where = "name ILIKE " + like
	}

	rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, category, description, price, quantity, low_stock_threshold, status, approve_reason, rejection_reason FROM product WHERE `+where+` ORDER BY created_at`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var id, name, userID, category, statusStr string
		var price, quantity, lowStockThreshold uint64
		var approveReason, rejectionReason *string
		var description string
		if err := rows.Scan(&id, &name, &userID, &category, &description, &price, &quantity, &lowStockThreshold, &statusStr, &approveReason, &rejectionReason); err != nil {
			return nil, err
		}

		product, err := domain.NewProduct(id)
		if err != nil {
			return nil, err
		}
		product.RestoreState(name, userID, category, description, price, quantity, lowStockThreshold, domain.ProductStatus(statusStr), domain.ProductApproveReason(deref(approveReason)), domain.ProductRejectionReason(deref(rejectionReason)), 1)
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *postgresRepository) Statistics(ctx context.Context, dateFrom, dateTo string) (domain.ModerationStats, error) {
	var stats domain.ModerationStats

	rows, err := r.pool.Query(ctx, `SELECT event, COUNT(*) FROM event WHERE created_at >= $1::timestamptz AND created_at <= $2::timestamptz GROUP BY event`, dateFrom, dateTo)
	if err != nil {
		return stats, err
	}

	for rows.Next() {
		var eventType string
		var count uint64
		if err := rows.Scan(&eventType, &count); err != nil {
			rows.Close()
			return stats, err
		}

		switch eventType {
		case domain.EventProductCreated:
			stats.TotalCreated += count
		case domain.EventProductApproved, domain.EventProductAutoApproved:
			stats.TotalApproved += count
		case domain.EventProductRejected:
			stats.TotalRejected += count
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return stats, err
	}

	// разбивка по модераторам
	modRows, err := r.pool.Query(ctx, `SELECT payload->>'ModeratorID', event, created_at, (SELECT MIN(created_at) FROM event WHERE entry_id = e.entry_id)
		FROM event e
		WHERE e.event IN ($1, $2) AND e.created_at >= $3::timestamptz AND e.created_at <= $4::timestamptz`,
		domain.EventProductApproved, domain.EventProductRejected, dateFrom, dateTo)
	if err != nil {
		return stats, err
	}
	defer modRows.Close()

	byModerator := map[string]*domain.ModeratorStat{}
	for modRows.Next() {
		var modID, eventType string
		var eventTime, createdTime time.Time
		if err := modRows.Scan(&modID, &eventType, &eventTime, &createdTime); err != nil {
			return stats, err
		}

		if modID == "" {
			continue
		}

		entry, ok := byModerator[modID]
		if !ok {
			entry = &domain.ModeratorStat{ModeratorID: modID}
			byModerator[modID] = entry
		}

		diffSeconds := eventTime.Sub(createdTime).Seconds()
		entry.AvgTimeSeconds += diffSeconds
		if eventType == domain.EventProductApproved {
			entry.TotalApproved++
		} else {
			entry.TotalRejected++
		}
	}
	if err := modRows.Err(); err != nil {
		return stats, err
	}

	// усреднение времени
	for _, entry := range byModerator {
		count := int(entry.TotalApproved) + int(entry.TotalRejected)
		if count > 0 {
			entry.AvgTimeSeconds /= float64(count)
		}
	}

	stats.ByModerator = make([]domain.ModeratorStat, 0, len(byModerator))
	for _, entry := range byModerator {
		stats.ByModerator = append(stats.ByModerator, *entry)
	}

	return stats, nil
}

func (r *postgresRepository) LoadTimestamps(ctx context.Context, productID string) (string, string, error) {
	var createdAt, updatedAt time.Time
	err := r.pool.QueryRow(ctx, `SELECT MIN(created_at), MAX(created_at) FROM event WHERE entry_id = $1`, productID).Scan(&createdAt, &updatedAt)
	if err != nil {
		return "", "", err
	}

	return createdAt.Format(time.RFC3339), updatedAt.Format(time.RFC3339), nil
}

func (r *postgresRepository) ExistsByKey(ctx context.Context, key string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM product WHERE idempotency_key = $1)`, key).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func nullableKey(key string) interface{} {
	if key == "" {
		return nil
	}
	return key
}

func eventName(payload interface{}) string {
	switch payload.(type) {
	case domain.ProductCreated:
		return domain.EventProductCreated
	case domain.ProductNameUpdated:
		return domain.EventProductUpdated
	case domain.ProductApproved:
		return domain.EventProductApproved
	case domain.ProductRejected:
		return domain.EventProductRejected
	case domain.ProductAutoRejected:
		return domain.EventProductAutoRejected
	case domain.ProductAutoApproved:
		return domain.EventProductAutoApproved
	case domain.ProductDeleted:
		return domain.EventProductDeleted
	case domain.ProductRestored:
		return domain.EventProductRestored
	case domain.ProductPriceUpdated:
		return domain.EventProductPriceChanged
	case domain.ProductQuantityUpdated:
		return domain.EventProductQuantityChanged
	case domain.ProductBlocked:
		return domain.EventProductBlocked
	case domain.ProductUnblocked:
		return domain.EventProductUnblocked
	case domain.ProductCategoryUpdated:
		return domain.EventProductCategoryChanged
	case domain.ProductDescriptionUpdated:
		return domain.EventProductDescriptionChanged
	}

	return ""
}
