-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         citext NOT NULL UNIQUE,
    password_hash text NOT NULL,
    display_name  text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions(user_id);

CREATE TYPE driver_source AS ENUM ('seed', 'user');

CREATE TABLE drivers (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id     uuid REFERENCES users(id) ON DELETE CASCADE, -- NULL = global seed row
    source       driver_source NOT NULL DEFAULT 'user',
    name         text NOT NULL,
    manufacturer text NOT NULL DEFAULT '',
    fs_hz        double precision NOT NULL,
    qes          double precision NOT NULL,
    qms          double precision NOT NULL,
    vas_l        double precision NOT NULL,
    re_ohm       double precision NOT NULL,
    le_mh        double precision NOT NULL DEFAULT 0,
    sd_cm2       double precision NOT NULL,
    xmax_mm      double precision NOT NULL DEFAULT 0,
    znom_ohm     double precision,
    pe_w         double precision,
    extra        jsonb NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX drivers_seed_name_idx ON drivers(name) WHERE source = 'seed';
CREATE INDEX drivers_owner_idx ON drivers(owner_id);

CREATE TABLE projects (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX projects_owner_idx ON projects(owner_id);

CREATE TABLE designs (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id         uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name               text NOT NULL,
    driver_id          uuid NOT NULL REFERENCES drivers(id),
    box                jsonb NOT NULL,
    final_variation_id uuid, -- FK added below, after design_variations exists
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX designs_project_idx ON designs(project_id);

-- Immutable snapshots of a design at save time: only label/notes may change.
CREATE TABLE design_variations (
    id                        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    design_id                 uuid NOT NULL REFERENCES designs(id) ON DELETE CASCADE,
    label                     text NOT NULL,
    notes                     text NOT NULL DEFAULT '',
    driver_snapshot           jsonb NOT NULL,
    box_snapshot              jsonb NOT NULL,
    created_from_variation_id uuid REFERENCES design_variations(id) ON DELETE SET NULL,
    created_at                timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX design_variations_design_idx ON design_variations(design_id);

ALTER TABLE designs
    ADD CONSTRAINT designs_final_variation_fk
    FOREIGN KEY (final_variation_id) REFERENCES design_variations(id) ON DELETE SET NULL;

CREATE TABLE comparisons (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX comparisons_project_idx ON comparisons(project_id);

CREATE TABLE comparison_variations (
    comparison_id uuid NOT NULL REFERENCES comparisons(id) ON DELETE CASCADE,
    variation_id  uuid NOT NULL REFERENCES design_variations(id) ON DELETE CASCADE,
    sort_order    int NOT NULL DEFAULT 0,
    PRIMARY KEY (comparison_id, variation_id)
);

-- +goose Down
DROP TABLE comparison_variations;
DROP TABLE comparisons;
ALTER TABLE designs DROP CONSTRAINT designs_final_variation_fk;
DROP TABLE design_variations;
DROP TABLE designs;
DROP TABLE projects;
DROP TABLE drivers;
DROP TYPE driver_source;
DROP TABLE sessions;
DROP TABLE users;
