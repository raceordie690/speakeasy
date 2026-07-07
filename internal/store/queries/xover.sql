-- name: CreateMeasurement :one
INSERT INTO driver_measurements (owner_id, driver_id, kind, name, freq_hz, value, phase_deg)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListMeasurements :many
SELECT m.*, d.name AS driver_name, d.manufacturer AS driver_manufacturer
FROM driver_measurements m
JOIN drivers d ON d.id = m.driver_id
WHERE m.owner_id = $1
ORDER BY m.created_at DESC;

-- name: GetMeasurement :one
SELECT * FROM driver_measurements WHERE id = $1 AND owner_id = $2;

-- name: DeleteMeasurement :execrows
DELETE FROM driver_measurements WHERE id = $1 AND owner_id = $2;

-- name: ListXovers :many
SELECT x.* FROM xovers x
JOIN projects p ON p.id = x.project_id
WHERE x.project_id = $1 AND p.owner_id = $2
ORDER BY x.updated_at DESC;

-- name: GetXover :one
SELECT x.* FROM xovers x
JOIN projects p ON p.id = x.project_id
WHERE x.id = $1 AND p.owner_id = $2;

-- name: CreateXover :one
INSERT INTO xovers (project_id, name, config)
SELECT p.id, $3, $4 FROM projects p
WHERE p.id = $1 AND p.owner_id = $2
RETURNING *;

-- name: UpdateXover :one
UPDATE xovers x SET name = $3, config = $4, updated_at = now()
FROM projects p
WHERE x.id = $1 AND p.id = x.project_id AND p.owner_id = $2
RETURNING x.*;

-- name: DeleteXover :execrows
DELETE FROM xovers x
USING projects p
WHERE x.id = $1 AND p.id = x.project_id AND p.owner_id = $2;
