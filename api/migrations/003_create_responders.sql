-- +goose Up
-- +goose StatementBegin
CREATE TABLE responders (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    role        TEXT NOT NULL DEFAULT 'support', -- 'lead' | 'support'
    joined_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (incident_id, user_id)
);

CREATE INDEX idx_responders_incident ON responders (incident_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS responders;
-- +goose StatementEnd
