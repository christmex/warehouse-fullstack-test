CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS items (
    id          UUID PRIMARY KEY,
    sku         TEXT NOT NULL,
    name        TEXT NOT NULL,
    category    TEXT NOT NULL,
    unit        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

-- Uniqueness applies only to non-deleted items so that soft-deleting and
-- re-creating an SKU is possible without a manual cleanup step.
CREATE UNIQUE INDEX IF NOT EXISTS items_sku_unique_active
    ON items (sku) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS items_category_idx ON items (category) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS items_name_idx     ON items (LOWER(name)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS locations (
    id    UUID PRIMARY KEY,
    code  TEXT NOT NULL UNIQUE,
    zone  TEXT NOT NULL,
    type  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS stocks (
    id           UUID PRIMARY KEY,
    item_id      UUID NOT NULL REFERENCES items(id),
    location_id  UUID NOT NULL REFERENCES locations(id),
    qty          INTEGER NOT NULL CHECK (qty >= 0),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (item_id, location_id)
);

CREATE INDEX IF NOT EXISTS stocks_item_idx ON stocks (item_id);

CREATE TABLE IF NOT EXISTS stock_movements (
    id           UUID PRIMARY KEY,
    item_id      UUID NOT NULL REFERENCES items(id),
    location_id  UUID NOT NULL REFERENCES locations(id),
    qty          INTEGER NOT NULL,
    kind         TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS stock_movements_item_idx ON stock_movements (item_id, created_at DESC);
