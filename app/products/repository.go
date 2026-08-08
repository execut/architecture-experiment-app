package products

import (
	"context"
	"encoding/json"
	"errors"

	"architecture-bricks/app/products/domain"
	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
	version "architecture-bricks/pkg/optimistic-locking/value-objects/domain"

	"github.com/google/uuid"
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

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	id := product.ID().String()
	_, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, version) VALUES ($1,$2,$3,$4)`,
		id, product.Name().String(), product.UserID().String(), product.Version().Value())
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

		_, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1,$2,$3,$4)`,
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
	default:
		return ""
	}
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

func (r *ProductRepository) decodeEvent(eventType string, payload []byte, version version.Version) (businessevents.Event, error) {
	switch eventType {
	case domain.EventTypeProductCreated:
		var event domain.EventProductCreated
		if err := json.Unmarshal(payload, &event); err != nil {
			return businessevents.Event{}, err
		}

		return businessevents.NewEvent(version.Next(), event), nil
	default:
		return businessevents.Event{}, errors.New("unknown event type")
	}
}
