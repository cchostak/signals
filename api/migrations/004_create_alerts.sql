-- +goose Up
-- +goose StatementBegin
CREATE TABLE alerts (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    source      alert_source NOT NULL,
    service     TEXT NOT NULL,
    severity    severity NOT NULL DEFAULT 'medium',
    symptom     TEXT NOT NULL,
    summary     TEXT NOT NULL DEFAULT '',
    raw_payload JSONB NOT NULL DEFAULT '{}',
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    incident_id UUID REFERENCES incidents(id) ON DELETE SET NULL -- set by Flink
);

CREATE INDEX idx_alerts_service     ON alerts (service);
CREATE INDEX idx_alerts_incident    ON alerts (incident_id);
CREATE INDEX idx_alerts_received    ON alerts (received_at DESC);
CREATE INDEX idx_alerts_source      ON alerts (source);

-- Aggregate metrics (updated by Flink metrics_sink job)
CREATE TABLE incident_metrics (
    incident_id  UUID PRIMARY KEY REFERENCES incidents(id) ON DELETE CASCADE,
    mtta_seconds INT,   -- mean time to assign (first responder)
    mttr_seconds INT,   -- mean time to resolve
    alert_count  INT NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS incident_metrics;
DROP TABLE IF EXISTS alerts;
-- +goose StatementEnd
