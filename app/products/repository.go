package products

import (
	"context"
	"encoding/json"
	"errors"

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

	_, err = tx.Exec(ctx, `INSERT INTO product (id, name, user_id, status, version) VALUES ($1, $2, $3, $4, $5)`,
		product.ID(), product.Name(), product.UserID(), string(product.Status()), product.Version())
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

		_, err = tx.Exec(ctx, `INSERT INTO event (id, entry_id, event, payload) VALUES ($1, $2, $3, $4)`,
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
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if !found {
		return domain.ErrProductNotFound
	}

	product.CleanEventList()

	return nil
}

func eventName(payload interface{}) string {
	switch payload.(type) {
	case domain.ProductCreated:
		return domain.EventProductCreated
	}

	return ""
}
