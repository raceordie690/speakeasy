-- name: ListDesigns :many
SELECT d.* FROM designs d
JOIN projects p ON p.id = d.project_id
WHERE d.project_id = $1 AND p.owner_id = $2
ORDER BY d.updated_at DESC;

-- name: GetDesign :one
SELECT d.* FROM designs d
JOIN projects p ON p.id = d.project_id
WHERE d.id = $1 AND p.owner_id = $2;

-- name: CreateDesign :one
INSERT INTO designs (project_id, name, driver_id, box)
SELECT p.id, $3, $4, $5 FROM projects p
WHERE p.id = $1 AND p.owner_id = $2
RETURNING *;

-- name: UpdateDesign :one
UPDATE designs d SET name = $3, driver_id = $4, box = $5, updated_at = now()
FROM projects p
WHERE d.id = $1 AND p.id = d.project_id AND p.owner_id = $2
RETURNING d.*;

-- name: DeleteDesign :execrows
DELETE FROM designs d
USING projects p
WHERE d.id = $1 AND p.id = d.project_id AND p.owner_id = $2;

-- name: SetFinalVariation :execrows
UPDATE designs d SET final_variation_id = $3, updated_at = now()
FROM projects p
WHERE d.id = $1 AND p.id = d.project_id AND p.owner_id = $2;

-- name: CreateVariation :one
INSERT INTO design_variations (design_id, label, notes, driver_snapshot, box_snapshot, created_from_variation_id)
SELECT d.id, $3, $4, $5, $6, $7 FROM designs d
JOIN projects p ON p.id = d.project_id
WHERE d.id = $1 AND p.owner_id = $2
RETURNING *;

-- name: ListVariations :many
SELECT v.* FROM design_variations v
JOIN designs d ON d.id = v.design_id
JOIN projects p ON p.id = d.project_id
WHERE v.design_id = $1 AND p.owner_id = $2
ORDER BY v.created_at DESC;

-- name: GetVariation :one
SELECT v.* FROM design_variations v
JOIN designs d ON d.id = v.design_id
JOIN projects p ON p.id = d.project_id
WHERE v.id = $1 AND p.owner_id = $2;

-- name: GetVariations :many
SELECT v.* FROM design_variations v
JOIN designs d ON d.id = v.design_id
JOIN projects p ON p.id = d.project_id
WHERE v.id = ANY(sqlc.arg(ids)::uuid[]) AND p.owner_id = sqlc.arg(owner_id);

-- name: UpdateVariationMeta :one
UPDATE design_variations v SET label = $3, notes = $4
FROM designs d, projects p
WHERE v.id = $1 AND d.id = v.design_id AND p.id = d.project_id AND p.owner_id = $2
RETURNING v.*;

-- name: DeleteVariation :execrows
DELETE FROM design_variations v
USING designs d, projects p
WHERE v.id = $1 AND d.id = v.design_id AND p.id = d.project_id AND p.owner_id = $2;
