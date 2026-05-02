-- +goose Up
CREATE TABLE on_call_schedules (
    id UUID PRIMARY KEY,
    service_name TEXT NOT NULL,
    user_id UUID NOT NULL,
    user_name TEXT NOT NULL,
    user_email TEXT NOT NULL,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_on_call_service_time ON on_call_schedules (service_name, start_time, end_time);

-- +goose Down
DROP TABLE on_call_schedules;
