package products

import (
	"context"
	"encoding/json"
	"errors"

	"architecture-bricks/app/products/domain"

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
