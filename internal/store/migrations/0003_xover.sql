-- +goose Up
CREATE TABLE driver_measurements (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    driver_id  uuid NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    kind       text NOT NULL, -- 'frd' (SPL response) | 'zma' (impedance)
    name       text NOT NULL,
    freq_hz    jsonb NOT NULL,
    value      jsonb NOT NULL, -- dB SPL for frd, ohms for zma
    phase_deg  jsonb,          -- NULL when the file had no phase column
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX driver_measurements_owner_idx ON driver_measurements(owner_id);

CREATE TABLE xovers (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       text NOT NULL,
    config     jsonb NOT NULL, -- ways, networks, sources (schema_version inside)
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX xovers_project_idx ON xovers(project_id);

-- +goose Down
DROP TABLE xovers;
DROP TABLE driver_measurements;
