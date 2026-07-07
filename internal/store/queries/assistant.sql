-- name: CreateDocument :one
INSERT INTO documents (owner_id, filename, source_url, content, size_bytes)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: CreateExtraction :one
INSERT INTO extractions (owner_id, document_id, status, model, draft, error)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: ListExtractions :many
SELECT e.id, e.document_id, e.status, e.model, e.draft, e.error, e.created_at
FROM extractions e
WHERE e.owner_id = $1
ORDER BY e.created_at DESC
LIMIT 20;
