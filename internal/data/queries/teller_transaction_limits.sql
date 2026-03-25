-- name: CreateTellerTransactionLimit :one
INSERT INTO teller_transaction_limits (
    teller_id,
    transaction_type_id,
    single_txn_limit,
    daily_limit,
    effective_from,
    effective_to,
    set_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: GetTellerTransactionLimitByID :one
SELECT * FROM teller_transaction_limits
WHERE id = $1;

-- name: ListTellerTransactionLimits :many
SELECT * FROM teller_transaction_limits
ORDER BY effective_from DESC;

-- name: GetActiveLimit :one
SELECT *
FROM teller_transaction_limits
WHERE teller_id = $1
  AND transaction_type_id = $2
  AND effective_from <= CURRENT_DATE
  AND (effective_to IS NULL OR effective_to >= CURRENT_DATE)
ORDER BY effective_from DESC
LIMIT 1;

-- name: UpdateTellerTransactionLimit :one
UPDATE teller_transaction_limits
SET
    single_txn_limit = $2,
    daily_limit = $3,
    effective_to = $4
WHERE id = $1
RETURNING *;

-- name: DeleteTellerTransactionLimit :exec
DELETE FROM teller_transaction_limits
WHERE id = $1;