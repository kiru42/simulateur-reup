-- name: ScenariosForUser :many
SELECT * FROM scenarios WHERE user_id = ?
ORDER BY created_at DESC, id DESC;

-- name: InsertScenario :one
INSERT INTO scenarios (user_id, name, commitment, vintages, horizon, multiple, delay, dividends, extra, dividends_end, payout, payout_start, reserve, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING *;

-- name: DeleteScenario :execrows
DELETE FROM scenarios WHERE id = ? AND user_id = ?;
