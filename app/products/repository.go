package products

import (
	"context"
	"errors"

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

// Load загружает агрегат и применяет к нему события. Для задачи создания
// агрегата загрузка не требуется, поэтому возвращает ошибку отсутствия.
func (r *Repository) Load(ctx context.Context, entity *domain.Product) error {
	return domain.ErrProductNotFound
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
		}
	}

	entity.CleanEventList()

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
