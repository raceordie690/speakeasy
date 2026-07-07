-- +goose Up
CREATE TABLE documents (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    filename   text NOT NULL DEFAULT '',
    source_url text NOT NULL DEFAULT '',
    content    bytea, -- NULL for URL-sourced documents
    size_bytes bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX documents_owner_idx ON documents(owner_id);

CREATE TABLE extractions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_id uuid REFERENCES documents(id) ON DELETE SET NULL,
    status      text NOT NULL, -- 'succeeded' | 'failed'
    model       text NOT NULL DEFAULT '',
    draft       jsonb,
    error       text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX extractions_owner_idx ON extractions(owner_id);

-- +goose Down
DROP TABLE extractions;
DROP TABLE documents;
