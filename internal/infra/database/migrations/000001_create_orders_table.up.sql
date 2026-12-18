CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY,
    customer_name TEXT NOT NULL,
    price NUMERIC(12, 2) NOT NULL CHECK (price > 0),
    tax NUMERIC(12, 2) NOT NULL CHECK (tax >= 0),
    final_price NUMERIC(12, 2) NOT NULL CHECK (final_price > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
