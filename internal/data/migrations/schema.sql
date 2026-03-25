-- +goose Up
CREATE TABLE teller_transaction_limits (
    id SERIAL PRIMARY KEY,
    teller_id INT NOT NULL REFERENCES users(id),
    transaction_type_id INT NOT NULL REFERENCES transaction_types(id),
    single_txn_limit DECIMAL(18,2) NOT NULL,
    daily_limit DECIMAL(18,2) NOT NULL,
    effective_from DATE NOT NULL,
    effective_to DATE,
    set_by INT NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT now(),

    UNIQUE (teller_id, transaction_type_id, effective_from)
);

-- +goose Down
DROP TABLE IF EXISTS teller_transaction_limits;
