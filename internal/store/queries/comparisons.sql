-- name: ListComparisons :many
SELECT c.* FROM comparisons c
JOIN projects p ON p.id = c.project_id
WHERE c.project_id = $1 AND p.owner_id = $2
ORDER BY c.updated_at DESC;

-- name: GetComparison :one
SELECT c.* FROM comparisons c
JOIN projects p ON p.id = c.project_id
WHERE c.id = $1 AND p.owner_id = $2;

-- name: CreateComparison :one
INSERT INTO comparisons (project_id, name)
SELECT p.id, $3 FROM projects p
WHERE p.id = $1 AND p.owner_id = $2
RETURNING *;

-- name: RenameComparison :one
UPDATE comparisons c SET name = $3, updated_at = now()
FROM projects p
WHERE c.id = $1 AND p.id = c.project_id AND p.owner_id = $2
RETURNING c.*;

-- name: DeleteComparison :execrows
DELETE FROM comparisons c
USING projects p
WHERE c.id = $1 AND p.id = c.project_id AND p.owner_id = $2;

-- name: ClearComparisonVariations :exec
DELETE FROM comparison_variations WHERE comparison_id = $1;

-- name: AddComparisonVariation :exec
INSERT INTO comparison_variations (comparison_id, variation_id, sort_order)
VALUES ($1, $2, $3);

-- name: ListComparisonVariationIDs :many
SELECT variation_id FROM comparison_variations
WHERE comparison_id = $1
ORDER BY sort_order;
