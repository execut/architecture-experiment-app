package products

import (
    "context"
    "encoding/json"
    "strconv"
    "time"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

// Event — событие жизненного цикла товара.
type Event struct {
    ID        string
    Event     string
    Payload   map[string]interface{}
    CreatedAt time.Time
}

// EventRepository — репозиторий событий, инкапсулирующий работу с хранилищем.
type EventRepository struct {
    pool *pgxpool.Pool
}

func NewEventRepository(ctx context.Context, databaseURL string) (*EventRepository, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, err
    }

    return &EventRepository{pool: pool}, nil
}

// Add сохраняет событие товара в хранилище.
func (r *EventRepository) Add(ctx context.Context, productID string, eventType string, payload map[string]interface{}, createdAt time.Time) error {
    payloadJSON, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = r.pool.Exec(ctx, `
        INSERT INTO event (id, entry_id, event, payload, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `, uuid.NewString(), productID, eventType, payloadJSON, createdAt)

    return err
}

// CountByType возвращает количество событий указанного типа за период.
func (r *EventRepository) CountByType(ctx context.Context, eventType string, from time.Time, to time.Time) (uint64, error) {
    var count uint64

    err := r.pool.QueryRow(ctx, `
        SELECT COUNT(*)
        FROM event
        WHERE event = $1 AND created_at >= $2 AND created_at < $3
    `, eventType, from, to).Scan(&count)

    if err != nil {
        return 0, err
    }

    return count, nil
}

// ListByProduct возвращает события товара в порядке их возникновения.
func (r *EventRepository) ListByProduct(ctx context.Context, productID string, eventType string) ([]Event, error) {
    query := `SELECT id, entry_id, event, payload, created_at FROM event WHERE entry_id = $1`
    args := []interface{}{productID}

    if eventType != "" {
        query += " AND event = $" + strconv.Itoa(len(args)+1)
        args = append(args, eventType)
    }

    query += " ORDER BY created_at"

    rows, err := r.pool.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var events []Event

    for rows.Next() {
        var event Event
        var entryID string
        var payloadJSON []byte

        if err := rows.Scan(&event.ID, &entryID, &event.Event, &payloadJSON, &event.CreatedAt); err != nil {
            return nil, err
        }

        payload := map[string]interface{}{}
        if err := json.Unmarshal(payloadJSON, &payload); err != nil {
            return nil, err
        }

        event.Payload = payload
        events = append(events, event)
    }

    return events, rows.Err()
}
