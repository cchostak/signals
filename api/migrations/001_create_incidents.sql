-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE severity AS ENUM ('critical', 'high', 'medium', 'low');
CREATE TYPE incident_status AS ENUM ('open', 'investigating', 'resolved', 'postmortem');
CREATE TYPE update_kind AS ENUM ('note', 'status_change', 'alert', 'deploy', 'owner_change');
CREATE TYPE visibility AS ENUM ('internal', 'public');
CREATE TYPE alert_source AS ENUM ('prometheus', 'grafana', 'sentry', 'github', 'custom');

CREATE TABLE incidents (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title        TEXT NOT NULL,
    severity     severity NOT NULL DEFAULT 'medium',
    status       incident_status NOT NULL DEFAULT 'open',
    service_name TEXT NOT NULL,
    slug         TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at  TIMESTAMPTZ
);

CREATE INDEX idx_incidents_status   ON incidents (status);
CREATE INDEX idx_incidents_severity ON incidents (severity);
CREATE INDEX idx_incidents_service  ON incidents (service_name);
CREATE INDEX idx_incidents_created  ON incidents (created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS incidents;
DROP TYPE IF EXISTS alert_source;
DROP TYPE IF EXISTS visibility;
DROP TYPE IF EXISTS update_kind;
DROP TYPE IF EXISTS incident_status;
DROP TYPE IF EXISTS severity;
-- +goose StatementEnd
