-- +goose Up
-- +goose StatementBegin
CREATE TABLE incident_updates (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    author_id   UUID NOT NULL,
    author_name TEXT NOT NULL,
    body        TEXT NOT NULL,
    kind        update_kind NOT NULL DEFAULT 'note',
    visibility  visibility NOT NULL DEFAULT 'internal',
    timestamp   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_updates_incident_id ON incident_updates (incident_id);
CREATE INDEX idx_updates_timestamp   ON incident_updates (timestamp DESC);
CREATE INDEX idx_updates_visibility  ON incident_updates (visibility) WHERE visibility = 'public';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS incident_updates;
-- +goose StatementEnd
