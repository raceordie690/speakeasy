-- name: ListDrivers :many
SELECT * FROM drivers
WHERE (source = 'seed' OR owner_id = $1)
  AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query) || '%' OR manufacturer ILIKE '%' || sqlc.arg(query) || '%')
ORDER BY source DESC, manufacturer, name;

-- name: GetDriver :one
SELECT * FROM drivers WHERE id = $1 AND (source = 'seed' OR owner_id = $2);

-- name: CreateDriver :one
INSERT INTO drivers (owner_id, source, name, manufacturer, fs_hz, qes, qms, vas_l,
                     re_ohm, le_mh, sd_cm2, xmax_mm, znom_ohm, pe_w, extra)
VALUES ($1, 'user', $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: UpdateDriver :one
UPDATE drivers SET
    name = $3, manufacturer = $4, fs_hz = $5, qes = $6, qms = $7, vas_l = $8,
    re_ohm = $9, le_mh = $10, sd_cm2 = $11, xmax_mm = $12, znom_ohm = $13,
    pe_w = $14, extra = $15, updated_at = now()
WHERE id = $1 AND owner_id = $2 AND source = 'user'
RETURNING *;

-- name: DeleteDriver :execrows
DELETE FROM drivers WHERE id = $1 AND owner_id = $2 AND source = 'user';

-- name: UpsertSeedDriver :exec
INSERT INTO drivers (source, name, manufacturer, fs_hz, qes, qms, vas_l, re_ohm,
                     le_mh, sd_cm2, xmax_mm, znom_ohm, pe_w, extra)
VALUES ('seed', $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (name) WHERE source = 'seed' DO UPDATE SET
    manufacturer = EXCLUDED.manufacturer, fs_hz = EXCLUDED.fs_hz,
    qes = EXCLUDED.qes, qms = EXCLUDED.qms, vas_l = EXCLUDED.vas_l,
    re_ohm = EXCLUDED.re_ohm, le_mh = EXCLUDED.le_mh, sd_cm2 = EXCLUDED.sd_cm2,
    xmax_mm = EXCLUDED.xmax_mm, znom_ohm = EXCLUDED.znom_ohm,
    pe_w = EXCLUDED.pe_w, extra = EXCLUDED.extra, updated_at = now();
