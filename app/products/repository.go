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

var _ productRepositoryContract = (*ProductRepository)(nil)

type productRepositoryContract interface {
	Create(ctx context.Context, params contract.CreateProduct, status contract.ProductStatus, approveReason contract.ProductApproveReason, rejectionReason contract.ProductRejectionReason) error
	Get(ctx context.Context, productID string) (contract.Product, int, error)
	Update(ctx context.Context, params contract.UpdateProduct, version int, resetModeration bool, autoReject bool) error
	UpdatePrice(ctx context.Context, productID string, price uint64, version int, resetModeration bool) error
	UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error
	Approve(ctx context.Context, productID string, name string, moderatorID string, approveReason contract.ProductApproveReason, version int) error
	Reject(ctx context.Context, productID string, name string, moderatorID string, rejectionReason contract.ProductRejectionReason, version int) error
	History(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error)
	Pending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error)
	Rejected(ctx context.Context) ([]contract.Product, error)
	List(ctx context.Context, params contract.ListProducts) ([]contract.Product, error)
	Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error)
	Delete(ctx context.Context, productID string, reason string, version int) error
	Restore(ctx context.Context, productID string, version int) error
	Block(ctx context.Context, productID string, reason string, version int) error
	Unblock(ctx context.Context, productID string, version int) error
	ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error)
}

type ProductRepository struct {
	pool *pgxpool.Pool
}

type eventPayload struct {
	Name            string `json:"name,omitempty"`
	ModeratorID     string `json:"moderator_id,omitempty"`
	ApproveReason   string `json:"approve_reason,omitempty"`
	RejectionReason string `json:"rejection_reason,omitempty"`
	Price           uint64 `json:"price,omitempty"`
	Quantity        uint64 `json:"quantity,omitempty"`
	Reason          string `json:"reason,omitempty"`
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, params contract.CreateProduct, status contract.ProductStatus, approveReason contract.ProductApproveReason, rejectionReason contract.ProductRejectionReason) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var idempotencyKey any
	if params.IdempotencyKey != "" {
		idempotencyKey = params.IdempotencyKey
	}

	_, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, category, price, quantity, description, idempotency_key, version) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		params.ProductID, params.Name, params.UserID, status, approveReason, rejectionReason, params.Category, params.Price, params.Quantity, params.Description, idempotencyKey, 1)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if params.IdempotencyKey != "" {
				return nil
			}

			return contract.ErrProductAlreadyExists
		}

		return err
	}

	createdPayload, err := json.Marshal(eventPayload{Name: params.Name})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), params.ProductID, contract.EventProductCreated, createdPayload); err != nil {
		return err
	}

	if status == contract.ProductStatusApproved {
		autoPayload, err := json.Marshal(eventPayload{Name: params.Name, ApproveReason: string(contract.ProductApproveReasonAuto)})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), params.ProductID, contract.EventProductAutoApproved, autoPayload); err != nil {
			return err
		}
	}

	if status == contract.ProductStatusRejected {
		rejectPayload, err := json.Marshal(eventPayload{Name: params.Name, RejectionReason: string(contract.ProductRejectionReasonAuto)})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), params.ProductID, contract.EventProductRejected, rejectPayload); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) Get(ctx context.Context, productID string) (contract.Product, int, error) {
	var product contract.Product
	var version int
	var approveReason *string
	var rejectionReason *string
	var createdAt time.Time
	var updatedAt *time.Time

	err := r.pool.QueryRow(ctx, `SELECT id, name, user_id, status, category, price, quantity, description, approve_reason, rejection_reason, created_at, updated_at, version FROM product WHERE id = $1`, productID).
		Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.Category, &product.Price, &product.Quantity, &product.Description, &approveReason, &rejectionReason, &createdAt, &updatedAt, &version)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return contract.Product{}, 0, contract.ErrProductNotFound
		}

		return contract.Product{}, 0, err
	}

	if approveReason != nil {
		product.ApproveReason = contract.ProductApproveReason(*approveReason)
	}

	if rejectionReason != nil {
		product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
	}

	product.CreatedAt = createdAt.Format(time.RFC3339)
	if updatedAt != nil {
		product.UpdatedAt = updatedAt.Format(time.RFC3339)
	} else {
		product.UpdatedAt = createdAt.Format(time.RFC3339)
	}

	return product, version, nil
}

func (r *ProductRepository) Update(ctx context.Context, params contract.UpdateProduct, version int, resetModeration bool, autoReject bool) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	sets := []string{}
	args := []any{}

	if params.Name != "" {
		args = append(args, params.Name)
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)))
	}

	if params.NewCategory != nil {
		args = append(args, *params.NewCategory)
		sets = append(sets, fmt.Sprintf("category = $%d", len(args)))
	}

	if params.NewPrice != nil {
		args = append(args, *params.NewPrice)
		sets = append(sets, fmt.Sprintf("price = $%d", len(args)))
	}

	if params.NewQuantity != nil {
		args = append(args, *params.NewQuantity)
		sets = append(sets, fmt.Sprintf("quantity = $%d", len(args)))
	}

	if params.NewDescription != nil {
		args = append(args, *params.NewDescription)
		sets = append(sets, fmt.Sprintf("description = $%d", len(args)))
	}

	if autoReject {
		args = append(args, contract.ProductStatusRejected)
		sets = append(sets, fmt.Sprintf("status = $%d", len(args)))
		args = append(args, contract.ProductRejectionReasonAuto)
		sets = append(sets, fmt.Sprintf("rejection_reason = $%d", len(args)))
		sets = append(sets, "approve_reason = NULL")
	} else if resetModeration {
		args = append(args, contract.ProductStatusPending)
		sets = append(sets, fmt.Sprintf("status = $%d", len(args)))
		sets = append(sets, "approve_reason = NULL", "rejection_reason = NULL")
	}

	productIDArg := len(args) + 1
	versionArg := len(args) + 2
	args = append(args, params.ProductID, version)

	query := "UPDATE product SET " + strings.Join(sets, ", ") + ", version = version + 1 WHERE id = $" + fmt.Sprintf("%d", productIDArg) + " AND version = $" + fmt.Sprintf("%d", versionArg)

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	if params.Name != "" {
		payload, err := json.Marshal(eventPayload{Name: params.Name})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), params.ProductID, contract.EventProductUpdated, payload); err != nil {
			return err
		}
	}

	if params.NewPrice != nil {
		payload, err := json.Marshal(eventPayload{Price: *params.NewPrice})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), params.ProductID, contract.EventProductPriceChanged, payload); err != nil {
			return err
		}
	}

	if params.NewQuantity != nil {
		payload, err := json.Marshal(eventPayload{Quantity: *params.NewQuantity})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), params.ProductID, contract.EventProductQuantityChanged, payload); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) UpdatePrice(ctx context.Context, productID string, price uint64, version int, resetModeration bool) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query := `UPDATE product SET price = $1, version = version + 1 WHERE id = $2 AND version = $3`
	args := []any{price, productID, version}
	if resetModeration {
		query = `UPDATE product SET price = $1, status = $4, approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $2 AND version = $3`
		args = append(args, contract.ProductStatusPending)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{Price: price})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductPriceChanged, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) UpdateQuantity(ctx context.Context, productID string, quantity uint64, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET quantity = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		quantity, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{Quantity: quantity})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductQuantityChanged, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) Approve(ctx context.Context, productID string, name string, moderatorID string, approveReason contract.ProductApproveReason, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET status = $1, approve_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
		contract.ProductStatusApproved, approveReason, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{
		Name:          name,
		ModeratorID:   moderatorID,
		ApproveReason: string(approveReason),
	})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductApproved, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) Reject(ctx context.Context, productID string, name string, moderatorID string, rejectionReason contract.ProductRejectionReason, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET status = $1, rejection_reason = $2, version = version + 1 WHERE id = $3 AND version = $4`,
		contract.ProductStatusRejected, rejectionReason, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{
		Name:            name,
		ModeratorID:     moderatorID,
		RejectionReason: string(rejectionReason),
	})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductRejected, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) History(ctx context.Context, productID string, eventType contract.ProductEvent, dateFrom string, dateTo string) ([]contract.ProductHistoryRow, error) {
	query := `SELECT id, event, payload FROM event WHERE entry_id = $1`
	args := []any{productID}

	if eventType != "" {
		args = append(args, eventType)
		query += fmt.Sprintf(" AND event = $%d", len(args))
	}

	if dateFrom != "" {
		args = append(args, dateFrom)
		query += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}

	if dateTo != "" {
		args = append(args, dateTo)
		query += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}

	query += " ORDER BY created_at"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []contract.ProductHistoryRow
	for rows.Next() {
		var row contract.ProductHistoryRow
		var payload []byte

		if err := rows.Scan(&row.ID, &row.Event, &payload); err != nil {
			return nil, err
		}

		var p eventPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, err
		}

		row.Name = p.Name
		row.ModeratorID = p.ModeratorID
		row.ApproveReason = contract.ProductApproveReason(p.ApproveReason)
		row.RejectionReason = contract.ProductRejectionReason(p.RejectionReason)
		row.Price = p.Price
		row.Quantity = p.Quantity
		row.Reason = p.Reason

		if row.Event == contract.EventProductPriceChanged || row.Event == contract.EventProductQuantityChanged {
			row.ID = ""
		}

		history = append(history, row)
	}

	return history, rows.Err()
}

func (r *ProductRepository) Pending(ctx context.Context, page uint64, limit uint64) ([]contract.Product, error) {
	query := `SELECT id, name, user_id, status FROM product WHERE status = $1 ORDER BY created_at`
	args := []any{contract.ProductStatusPending}

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, limit)

		query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
		args = append(args, (page-1)*limit)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

func (r *ProductRepository) Rejected(ctx context.Context) ([]contract.Product, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, status, rejection_reason FROM product WHERE status = $1 ORDER BY created_at`, contract.ProductStatusRejected)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []contract.Product
	for rows.Next() {
		var product contract.Product
		var rejectionReason *string

		if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &rejectionReason); err != nil {
			return nil, err
		}

		if rejectionReason != nil {
			product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
		}

		products = append(products, product)
	}

	return products, rows.Err()
}

func (r *ProductRepository) List(ctx context.Context, params contract.ListProducts) ([]contract.Product, error) {
	query := `SELECT id, name, user_id, status, category, price, approve_reason, rejection_reason FROM product`
	conditions := []string{}
	args := []any{}

	if params.Status != "" {
		args = append(args, params.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}

	if params.Category != "" {
		args = append(args, params.Category)
		conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
	}

	if params.PriceFrom > 0 {
		args = append(args, params.PriceFrom)
		conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)))
	}

	if params.PriceTo > 0 {
		args = append(args, params.PriceTo)
		conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)))
	}

	if params.CreatedFrom != "" {
		args = append(args, params.CreatedFrom)
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)))
	}

	if params.CreatedTo != "" {
		args = append(args, params.CreatedTo)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy := "created_at"
	orderDir := "ASC"
	if params.SortBy == "price" {
		orderBy = "price"
	}
	if strings.EqualFold(params.SortOrder, "desc") {
		orderDir = "DESC"
	}

	query += " ORDER BY " + orderBy + " " + orderDir

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []contract.Product
	for rows.Next() {
		var product contract.Product
		var approveReason *string
		var rejectionReason *string

		if err := rows.Scan(&product.ID, &product.Name, &product.UserID, &product.Status, &product.Category, &product.Price, &approveReason, &rejectionReason); err != nil {
			return nil, err
		}

		if approveReason != nil {
			product.ApproveReason = contract.ProductApproveReason(*approveReason)
		}

		if rejectionReason != nil {
			product.RejectionReason = contract.ProductRejectionReason(*rejectionReason)
		}

		products = append(products, product)
	}

	return products, rows.Err()
}

func (r *ProductRepository) Search(ctx context.Context, query string, searchIn string) ([]contract.Product, error) {
	where := "name ILIKE $1"
	switch searchIn {
	case "description":
		where = "description ILIKE $1"
	case "all":
		where = "(name ILIKE $1 OR description ILIKE $1)"
	}

	rows, err := r.pool.Query(ctx, `SELECT id, name, user_id, status FROM product WHERE `+where+` ORDER BY created_at`, "%"+query+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

func (r *ProductRepository) Delete(ctx context.Context, productID string, reason string, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		contract.ProductStatusDeleted, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{Reason: reason})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductDeleted, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) Restore(ctx context.Context, productID string, version int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE product SET status = $1, approve_reason = NULL, rejection_reason = NULL, version = version + 1 WHERE id = $2 AND version = $3`,
		contract.ProductStatusPending, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	return nil
}

func (r *ProductRepository) Block(ctx context.Context, productID string, reason string, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		contract.ProductStatusBlocked, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{Reason: reason})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductBlocked, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) Unblock(ctx context.Context, productID string, version int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	tag, err := tx.Exec(ctx, `UPDATE product SET status = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		contract.ProductStatusPending, productID, version)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return contract.ErrProductAlreadyChanged
	}

	payload, err := json.Marshal(eventPayload{})
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), productID, contract.EventProductUnblocked, payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *ProductRepository) ModerationStatistics(ctx context.Context, dateFrom string, dateTo string) (contract.ModerationStats, error) {
	stats := contract.ModerationStats{
		PeriodStart: dateFrom,
		PeriodEnd:   dateTo,
	}

	args := []any{}
	conditions := ""
	if dateFrom != "" {
		args = append(args, dateFrom)
		conditions += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	if dateTo != "" {
		args = append(args, dateTo)
		conditions += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}

	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM product WHERE TRUE`+conditions, args...).Scan(&stats.TotalCreated); err != nil {
		return contract.ModerationStats{}, err
	}

	approveArgs := []any{contract.EventProductApproved}
	approveConditions := ""
	if dateFrom != "" {
		approveArgs = append(approveArgs, dateFrom)
		approveConditions += fmt.Sprintf(" AND created_at >= $%d", len(approveArgs))
	}
	if dateTo != "" {
		approveArgs = append(approveArgs, dateTo)
		approveConditions += fmt.Sprintf(" AND created_at <= $%d", len(approveArgs))
	}

	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM event WHERE event = $1`+approveConditions, approveArgs...).Scan(&stats.TotalApproved); err != nil {
		return contract.ModerationStats{}, err
	}

	rejectArgs := []any{contract.EventProductRejected}
	rejectConditions := ""
	if dateFrom != "" {
		rejectArgs = append(rejectArgs, dateFrom)
		rejectConditions += fmt.Sprintf(" AND created_at >= $%d", len(rejectArgs))
	}
	if dateTo != "" {
		rejectArgs = append(rejectArgs, dateTo)
		rejectConditions += fmt.Sprintf(" AND created_at <= $%d", len(rejectArgs))
	}

	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM event WHERE event = $1`+rejectConditions, rejectArgs...).Scan(&stats.TotalRejected); err != nil {
		return contract.ModerationStats{}, err
	}

	modArgs := []any{contract.EventProductApproved, contract.EventProductRejected}
	modConditions := ""
	if dateFrom != "" {
		modArgs = append(modArgs, dateFrom)
		modConditions += fmt.Sprintf(" AND created_at >= $%d", len(modArgs))
	}
	if dateTo != "" {
		modArgs = append(modArgs, dateTo)
		modConditions += fmt.Sprintf(" AND created_at <= $%d", len(modArgs))
	}

	rows, err := r.pool.Query(ctx, `SELECT payload->>'moderator_id', event, COUNT(*) FROM event WHERE (event = $1 OR event = $2)`+modConditions+` AND payload->>'moderator_id' IS NOT NULL GROUP BY payload->>'moderator_id', event`, modArgs...)
	if err != nil {
		return contract.ModerationStats{}, err
	}
	defer rows.Close()

	byModerator := map[string]*contract.ModeratorStat{}
	for rows.Next() {
		var moderatorID string
		var event string
		var count int64

		if err := rows.Scan(&moderatorID, &event, &count); err != nil {
			return contract.ModerationStats{}, err
		}

		stat, ok := byModerator[moderatorID]
		if !ok {
			stat = &contract.ModeratorStat{ModeratorID: moderatorID}
			byModerator[moderatorID] = stat
		}

		if event == string(contract.EventProductApproved) {
			stat.TotalApproved += uint64(count)
		} else {
			stat.TotalRejected += uint64(count)
		}
	}

	for _, stat := range byModerator {
		stats.ByModerator = append(stats.ByModerator, *stat)
	}

	return stats, rows.Err()
}
