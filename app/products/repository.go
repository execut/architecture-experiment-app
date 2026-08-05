package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"architecture-bricks/app/products/domain"
	eventdomain "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	versiondomain "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.Repository = (*productRepository)(nil)

type productRepository struct {
	pool *pgxpool.Pool
}

func newProductRepository(pool *pgxpool.Pool) *productRepository {
	return &productRepository{pool: pool}
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product, idempotencyKey string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var idempotencyValue any
	if idempotencyKey == "" {
		idempotencyValue = nil
	} else {
		idempotencyValue = idempotencyKey

		var storedKey *string
		if scanErr := tx.QueryRow(ctx, `SELECT idempotency_key FROM product WHERE id = $1`, product.ID().String()).Scan(&storedKey); scanErr == nil && storedKey != nil && *storedKey == idempotencyKey {
			return nil
		}
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO product (id, name, user_id, status, approve_reason, rejection_reason, version, category, price, quantity, low_stock_threshold, description, updated_at, idempotency_key)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), $13)
    `, product.ID().String(), product.Name().Value(), product.UserID().String(), product.Status().String(), product.ApproveReason().Value(), product.RejectionReason().Value(), product.Version().Value(), product.Category().Value(), product.Price().Value(), product.Quantity().Value(), product.LowStockThreshold().Value(), product.Description().Value(), idempotencyValue)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrProductAlreadyExists
		}

		return fmt.Errorf("insert product: %w", err)
	}

	for i, event := range product.EventList() {
		if err := insertEvent(ctx, tx, product.ID(), event, i); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *productRepository) Load(ctx context.Context, product *domain.Product) error {
	row := r.pool.QueryRow(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, version, category, price, quantity, low_stock_threshold, description, created_at::text, updated_at::text
        FROM product
        WHERE id = $1
    `, product.ID().String())

	loaded, err := buildProductFromRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}
	if err != nil {
		return fmt.Errorf("load product: %w", err)
	}

	*product = *loaded

	return nil
}

func (r *productRepository) ListByStatus(ctx context.Context, status domain.ProductStatus, page, limit uint64) ([]*domain.Product, error) {
	query := `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, version, category, price, quantity, low_stock_threshold, description, created_at::text, updated_at::text
        FROM product
        WHERE status = $1
        ORDER BY id
    `

	var args []any
	args = append(args, status.String())
	argIndex := 2

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
		argIndex++

		offset := uint64(0)
		if page > 0 {
			offset = (page - 1) * limit
		}

		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, offset)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query products by status: %w", err)
	}

	defer rows.Close()

	var products []*domain.Product

	for rows.Next() {
		product, err := buildProductFromRow(rows)
		if err != nil {
			return nil, fmt.Errorf("build product by status: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products by status: %w", err)
	}

	return products, nil
}

func (r *productRepository) List(ctx context.Context, filter domain.ListFilter) ([]*domain.Product, error) {
	query := `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, version, category, price, quantity, low_stock_threshold, description, created_at::text, updated_at::text
        FROM product
    `

	var conditions []string
	var args []any
	argIndex := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, filter.Status.String())
		argIndex++
	}

	if filter.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, filter.Category)
		argIndex++
	}

	if filter.PriceFrom > 0 {
		conditions = append(conditions, fmt.Sprintf("price >= $%d", argIndex))
		args = append(args, filter.PriceFrom)
		argIndex++
	}

	if filter.PriceTo > 0 {
		conditions = append(conditions, fmt.Sprintf("price <= $%d", argIndex))
		args = append(args, filter.PriceTo)
		argIndex++
	}

	if filter.CreatedFrom != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::date", argIndex))
		args = append(args, filter.CreatedFrom)
		argIndex++
	}

	if filter.CreatedTo != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::date", argIndex))
		args = append(args, filter.CreatedTo)
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	orderBy := "id"
	switch filter.SortBy {
	case "price":
		orderBy = "price"
	case "created_at":
		orderBy = "created_at"
	}

	orderDir := "ASC"
	if filter.SortOrder == "desc" {
		orderDir = "DESC"
	}

	query += " ORDER BY " + orderBy + " " + orderDir

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}

	defer rows.Close()

	var products []*domain.Product

	for rows.Next() {
		product, err := buildProductFromRow(rows)
		if err != nil {
			return nil, fmt.Errorf("build product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *productRepository) Search(ctx context.Context, query, searchIn string) ([]*domain.Product, error) {
	where := "name ILIKE '%' || $1 || '%'"
	switch searchIn {
	case "description":
		where = "description ILIKE '%' || $1 || '%'"
	case "all":
		where = "(name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')"
	}

	rows, err := r.pool.Query(ctx, `
        SELECT id, name, user_id, status, approve_reason, rejection_reason, version, category, price, quantity, low_stock_threshold, description, created_at::text, updated_at::text
        FROM product
        WHERE `+where+`
        ORDER BY id
    `, query)
	if err != nil {
		return nil, fmt.Errorf("search products: %w", err)
	}

	defer rows.Close()

	var products []*domain.Product

	for rows.Next() {
		product, err := buildProductFromRow(rows)
		if err != nil {
			return nil, fmt.Errorf("build search product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search products: %w", err)
	}

	return products, nil
}

func (r *productRepository) CountPendingByUser(ctx context.Context, userID domain.UserID) (uint64, error) {
	var count uint64

	err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*)
        FROM product
        WHERE user_id = $1 AND status = $2
    `, userID.String(), domain.StatusPending.String()).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count pending products: %w", err)
	}

	return count, nil
}

func (r *productRepository) Statistics(ctx context.Context, from, to string) (domain.ModerationStats, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT event, payload
        FROM event
        WHERE created_at >= $1::date AND created_at <= $2::date
    `, from, to)
	if err != nil {
		return domain.ModerationStats{}, fmt.Errorf("query statistics: %w", err)
	}

	defer rows.Close()

	stats := domain.ModerationStats{
		PeriodStart: from,
		PeriodEnd:   to,
	}

	perModerator := map[string]*domain.ModeratorStat{}

	for rows.Next() {
		var eventType string
		var payloadJSON []byte

		if err := rows.Scan(&eventType, &payloadJSON); err != nil {
			return domain.ModerationStats{}, fmt.Errorf("scan statistics: %w", err)
		}

		switch eventType {
		case "product_created":
			stats.TotalCreated++
		case "product_approved", "product_auto_approved":
			stats.TotalApproved++
		case "product_rejected":
			stats.TotalRejected++
		}

		if eventType == "product_approved" || eventType == "product_rejected" {
			var payload map[string]any
			if err := json.Unmarshal(payloadJSON, &payload); err != nil {
				return domain.ModerationStats{}, fmt.Errorf("unmarshal statistics payload: %w", err)
			}

			moderatorID := stringValue(payload["moderator_id"])
			if moderatorID == "" {
				continue
			}

			mod := perModerator[moderatorID]
			if mod == nil {
				mod = &domain.ModeratorStat{ModeratorID: moderatorID}
				perModerator[moderatorID] = mod
			}

			if eventType == "product_approved" {
				mod.TotalApproved++
			} else {
				mod.TotalRejected++
			}
		}
	}

	if err := rows.Err(); err != nil {
		return domain.ModerationStats{}, fmt.Errorf("iterate statistics: %w", err)
	}

	for _, mod := range perModerator {
		stats.ByModerator = append(stats.ByModerator, *mod)
	}

	return stats, nil
}

func buildProductFromRow(row pgx.Row) (*domain.Product, error) {
	var (
		id                string
		name              string
		userID            string
		status            string
		approveReason     *string
		rejectionReason   *string
		version           int
		category          string
		price             uint64
		quantity          uint64
		lowStockThreshold uint64
		description       string
		createdAt         string
		updatedAt         *string
	)

	if err := row.Scan(&id, &name, &userID, &status, &approveReason, &rejectionReason, &version, &category, &price, &quantity, &lowStockThreshold, &description, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	versionVO, err := versiondomain.NewVersion(version)
	if err != nil {
		return nil, err
	}

	productID, _ := domain.NewProductID(id)
	userIDVO, _ := domain.NewUserID(userID)
	nameVO, _ := domain.NewProductName(name)
	categoryVO, _ := domain.NewProductCategory(category)
	priceVO, _ := domain.NewPrice(price)
	quantityVO, _ := domain.NewQuantity(quantity)
	lowStockThresholdVO, _ := domain.NewLowStockThreshold(lowStockThreshold)
	descriptionVO, _ := domain.NewDescription(description)

	product := domain.NewProduct(productID)
	product.SetTimestamps(createdAt, updatedAt)
	product.AddAndApplyEvent(eventdomain.NewEvent(versionVO, domain.ProductCreated{
		ProductID:         productID,
		UserID:            userIDVO,
		Name:              nameVO,
		Category:          categoryVO,
		Price:             priceVO,
		Quantity:          quantityVO,
		LowStockThreshold: lowStockThresholdVO,
		Description:       descriptionVO,
	}))

	if domain.ProductStatus(status) == domain.StatusApproved && approveReason != nil {
		reasonVO, _ := domain.NewApproveReason(*approveReason)
		product.AddAndApplyEvent(eventdomain.NewEvent(versionVO, domain.ProductApproved{
			ApproveReason: reasonVO,
		}))
	}

	if domain.ProductStatus(status) == domain.StatusRejected && rejectionReason != nil {
		var reasonVO domain.RejectionReason
		switch *rejectionReason {
		case "Moderator":
			reasonVO = domain.NewModeratorRejectionReason()
		case "Auto":
			reasonVO = domain.NewAutoRejectionReason()
		default:
			reasonVO, _ = domain.NewRejectionReason(*rejectionReason)
		}
		product.AddAndApplyEvent(eventdomain.NewEvent(versionVO, domain.ProductRejected{
			RejectionReason: reasonVO,
		}))
	}

	if domain.ProductStatus(status) == domain.StatusDeleted {
		product.AddAndApplyEvent(eventdomain.NewEvent(versionVO, domain.ProductDeleted{}))
	}

	if domain.ProductStatus(status) == domain.StatusBlocked {
		product.AddAndApplyEvent(eventdomain.NewEvent(versionVO, domain.ProductBlocked{}))
	}

	product.CleanEventList()

	return product, nil
}

func (r *productRepository) Save(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	events := product.EventList()

	expectedVersion := product.Version().Value() - 1
	if len(events) > 0 {
		expectedVersion = events[0].Version().Value() - 1
	}

	tag, err := tx.Exec(ctx, `
        UPDATE product
        SET name = $1, status = $2, approve_reason = $3, rejection_reason = $4, price = $5, quantity = $6, category = $7, description = $8, version = version + 1, updated_at = NOW()
        WHERE id = $9 AND version = $10
    `, product.Name().Value(), product.Status().String(), product.ApproveReason().Value(), product.RejectionReason().Value(), product.Price().Value(), product.Quantity().Value(), product.Category().Value(), product.Description().Value(), product.ID().String(), expectedVersion)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	for i, event := range events {
		if err := insertEvent(ctx, tx, product.ID(), event, i); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	product.CleanEventList()

	return nil
}

func (r *productRepository) History(ctx context.Context, productID domain.ProductID, eventType, from, to string) ([]domain.HistoryRow, error) {
	query := `
        SELECT id, event, payload
        FROM event
        WHERE entry_id = $1
    `

	var args []any
	args = append(args, productID.String())
	argIndex := 2

	if eventType != "" {
		query += fmt.Sprintf(" AND event = $%d", argIndex)
		args = append(args, eventType)
		argIndex++
	}

	if from != "" {
		query += fmt.Sprintf(" AND created_at >= $%d::date", argIndex)
		args = append(args, from)
		argIndex++
	}

	if to != "" {
		query += fmt.Sprintf(" AND created_at <= $%d::date", argIndex)
		args = append(args, to)
		argIndex++
	}

	query += " ORDER BY created_at, id"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}

	defer rows.Close()

	var history []domain.HistoryRow

	for rows.Next() {
		var (
			id          string
			eventType   string
			payloadJSON []byte
		)

		if err := rows.Scan(&id, &eventType, &payloadJSON); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}

		var payload map[string]any
		if err := json.Unmarshal(payloadJSON, &payload); err != nil {
			return nil, fmt.Errorf("unmarshal history payload: %w", err)
		}

		row := domain.HistoryRow{
			Event: eventType,
			Name:  stringValue(payload["name"]),
		}

		if eventType != "product_quantity_changed" && eventType != "product_price_changed" {
			row.ID = id
		}

		if approveReason := stringValue(payload["approve_reason"]); approveReason != "" {
			row.ApproveReason = approveReason
		}
		if rejectionReason := stringValue(payload["rejection_reason"]); rejectionReason != "" {
			row.RejectionReason = rejectionReason
		}
		if moderatorID := stringValue(payload["moderator_id"]); moderatorID != "" {
			row.ModeratorID = moderatorID
		}
		if quantity := uint64Value(payload["quantity"]); quantity != 0 {
			row.Quantity = quantity
		}
		if price := uint64Value(payload["price"]); price != 0 {
			row.Price = price
		}
		if reason := stringValue(payload["reason"]); reason != "" {
			row.Reason = reason
		}

		history = append(history, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate history: %w", err)
	}

	return history, nil
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}

	if s, ok := value.(string); ok {
		return s
	}

	return ""
}

func uint64Value(value any) uint64 {
	switch v := value.(type) {
	case float64:
		return uint64(v)
	case int:
		return uint64(v)
	case int64:
		return uint64(v)
	}

	return 0
}

func insertEvent(ctx context.Context, tx pgx.Tx, productID domain.ProductID, event eventdomain.Event, index int) error {
	var eventType string
	var payload any

	switch e := event.Payload().(type) {
	case domain.ProductCreated:
		eventType = "product_created"
		payload = map[string]any{
			"product_id":  e.ProductID.String(),
			"user_id":     e.UserID.String(),
			"name":        e.Name.Value(),
			"category":    e.Category.Value(),
			"price":       e.Price.Value(),
			"quantity":    e.Quantity.Value(),
			"description": e.Description.Value(),
			"status":      domain.StatusPending.String()}
	case domain.ProductUpdated:
		eventType = "product_updated"
		payload = map[string]any{
			"name":    e.Name.Value(),
			"version": event.Version().Value(),
		}
	case domain.ProductApproved:
		eventType = "product_approved"
		payload = map[string]any{
			"name":           e.Name.Value(),
			"moderator_id":   e.ModeratorID.String(),
			"approve_reason": e.ApproveReason.Value(),
			"version":        event.Version().Value(),
		}
	case domain.ProductRejected:
		eventType = "product_rejected"
		payload = map[string]any{
			"name":             e.Name.Value(),
			"moderator_id":     e.ModeratorID.String(),
			"rejection_reason": e.RejectionReason.Value(),
			"version":          event.Version().Value(),
		}
	case domain.ProductAutoApproved:
		eventType = "product_auto_approved"
		payload = map[string]any{
			"name":           e.Name.Value(),
			"approve_reason": e.ApproveReason.Value(),
			"version":        event.Version().Value(),
		}
	case domain.ProductAutoRejected:
		eventType = "product_auto_rejected"
		payload = map[string]any{
			"rejection_reason": e.RejectionReason.Value(),
			"version":          event.Version().Value(),
		}
	case domain.ProductDeleted:
		eventType = "product_deleted"
		payload = map[string]any{
			"reason":  e.Reason,
			"version": event.Version().Value(),
		}
	case domain.ProductRestored:
		eventType = "product_restored"
		payload = map[string]any{
			"version": event.Version().Value(),
		}
	case domain.ProductPriceChanged:
		eventType = "product_price_changed"
		payload = map[string]any{
			"price":   e.Price.Value(),
			"version": event.Version().Value(),
		}
    case domain.ProductQuantityChanged:
        eventType = "product_quantity_changed"
        payload = map[string]any{
            "quantity": e.Quantity.Value(),
            "version":  event.Version().Value(),
        }
    case domain.ProductCategoryChanged:
        eventType = "product_category_changed"
        payload = map[string]any{
            "category": e.Category.Value(),
            "version":  event.Version().Value(),
        }
    case domain.ProductDescriptionChanged:
        eventType = "product_description_changed"
        payload = map[string]any{
            "description": e.Description.Value(),
            "version":     event.Version().Value(),
        }
	case domain.ProductBlocked:
		eventType = "product_blocked"
		payload = map[string]any{
			"moderator_id": e.ModeratorID.String(),
			"reason":       e.Reason,
			"version":      event.Version().Value(),
		}
	case domain.ProductUnblocked:
		eventType = "product_unblocked"
		payload = map[string]any{
			"version": event.Version().Value(),
		}
	default:
		return fmt.Errorf("unknown event type %T", event.Payload())
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}

	createdAt := time.Now().Add(time.Duration(index) * time.Microsecond)

	_, err = tx.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `, uuid.NewString(), productID.String(), eventType, payloadJSON, createdAt)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}

	return nil
}
