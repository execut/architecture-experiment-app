package domain

import "context"

// Repository — интерфейс репозитория агрегата Product. Загружает и сохраняет
// агрегаты, работая только с доменными структурами.
type Repository interface {
	Load(ctx context.Context, entity *Product) error
	Save(ctx context.Context, entity *Product) error
}
