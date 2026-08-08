package products

import (
	"context"
	"errors"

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
	const query = `SELECT name, user_id, status, COALESCE(approve_reason, ''), COALESCE(rejection_reason, ''), version FROM product WHERE id = $1`

	var name, userID, status, approveReason, rejectionReason string
	var version int64
	err := r.pool.QueryRow(ctx, query, entity.ID()).Scan(&name, &userID, &status, &approveReason, &rejectionReason, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}
	if err != nil {
		return err
	}

	entity.Restore(name, userID, status, approveReason, rejectionReason, version)

	return nil
}

// Save сохраняет агрегат, разбирая накопленные бизнес-события, затем чистит
// их список.
func (r *Repository) Save(ctx context.Context, entity *domain.Product) error {
	for _, event := range entity.EventList() {
		switch event.Payload().(type) {
		case domain.ProductCreated:
			if err := r.createProduct(ctx, entity); err != nil {
				return err
			}
		case domain.ProductUpdated:
			if err := r.updateProduct(ctx, entity); err != nil {
				return err
			}
		case domain.ProductApproved:
			if err := r.approveProduct(ctx, entity); err != nil {
				return err
			}
		case domain.ProductRejected:
			if err := r.rejectProduct(ctx, entity); err != nil {
				return err
			}
		}
	}

	entity.CleanEventList()

	return nil
}

func (r *Repository) updateProduct(ctx context.Context, entity *domain.Product) error {
	const query = `UPDATE product SET name = $1, version = version + 1
		WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.Name(),
		entity.ID(),
		entity.Version()-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}

func (r *Repository) approveProduct(ctx context.Context, entity *domain.Product) error {
	const query = `UPDATE product SET status = 'approved', approve_reason = $1,
		version = version + 1 WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.ApproveReason(),
		entity.ID(),
		entity.Version()-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}

func (r *Repository) rejectProduct(ctx context.Context, entity *domain.Product) error {
	const query = `UPDATE product SET status = 'rejected', rejection_reason = $1,
		version = version + 1 WHERE id = $2 AND version = $3`

	cmd, err := r.pool.Exec(ctx, query,
		entity.RejectionReason(),
		entity.ID(),
		entity.Version()-1,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrProductAlreadyChanged
	}

	return nil
}

func (r *Repository) createProduct(ctx context.Context, entity *domain.Product) error {
	const query = `INSERT INTO product (id, name, user_id, status, version)
		VALUES ($1, $2, $3, 'pending', $4)`

	_, err := r.pool.Exec(ctx, query,
		entity.ID(),
		entity.Name(),
		entity.UserID(),
		entity.Version(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrProductAlreadyExists
		}

		return err
	}

	return nil
}
