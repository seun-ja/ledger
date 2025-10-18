CREATE TABLE IF NOT EXISTS accounts (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    currency TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    last_updated TIMESTAMP DEFAULT NOW(),
    balance BIGINT DEFAULT 0,
    snapshot JSONB DEFAULT '[]'::jsonb
);

CREATE TABLE IF NOT EXISTS transactions (
    reference_id TEXT PRIMARY KEY,
    amount NUMERIC(12,2) NOT NULL,
    account_id TEXT NOT NULL REFERENCES accounts(id),
    created_at TIMESTAMP DEFAULT NOW(),
    direction TEXT CHECK (direction IN ('credit', 'debit')) NOT NULL
);
