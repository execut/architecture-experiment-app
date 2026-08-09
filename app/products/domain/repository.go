package domain

import (
	"context"
	"errors"

	businessevents "architecture-bricks/pkg/optimistic-locking/business-events/value-objects/domain"
)

var ErrProductAlreadyExists = errors.New("product already exists")
var ErrProductNotFound = errors.New("product not found")
var ErrProductAlreadyChanged = errors.New("product already changed by other request")

// ModeratorStat — статистика модератора.
type ModeratorStat struct {
	ModeratorID   string
	TotalApproved uint64
	TotalRejected uint64
}

// EventRecord — запись бизнес-события с идентификатором из хранилища.
type EventRecord struct {
	ID    string
	Event businessevents.Event
}

type Repository interface {
	Create(ctx context.Context, product *Product, idempotencyKey string) error
	Load(ctx context.Context, id ProductID) (*Product, error)
	Save(ctx context.Context, product *Product) error
	Events(ctx context.Context, id ProductID, dateFrom string, dateTo string) ([]EventRecord, error)
	Pending(ctx context.Context, page uint64, limit uint64) ([]*Product, error)
	Rejected(ctx context.Context) ([]*Product, error)
	List(ctx context.Context, status Status, category Category, priceFrom uint64, priceTo uint64, sortBy string, sortOrder string, createdFrom string, createdTo string) ([]*Product, error)
	Search(ctx context.Context, query string, searchIn string) ([]*Product, error)
	ModerationStats(ctx context.Context, dateFrom string, dateTo string) (created uint64, approved uint64, rejected uint64, byModerator []ModeratorStat, err error)
	Timestamps(ctx context.Context, id ProductID) (createdAt string, updatedAt string, err error)
}
