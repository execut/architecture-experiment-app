CREATE TABLE product (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    user_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    approve_reason TEXT,
    rejection_reason TEXT,
    category TEXT NOT NULL DEFAULT '',
    price BIGINT NOT NULL DEFAULT 0,
    quantity BIGINT NOT NULL DEFAULT 0,
    low_stock_threshold BIGINT NOT NULL DEFAULT 0,
    deleted_at TIMESTAMPTZ,
    blocked_at TIMESTAMPTZ,
    version INT NOT NULL DEFAULT 1
);

CREATE TABLE event (
    id UUID PRIMARY KEY,
    entry_id UUID NOT NULL,
    event TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX event_entry_id_idx ON event (entry_id);
