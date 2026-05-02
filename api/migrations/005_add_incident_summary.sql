-- +goose Up
ALTER TABLE incidents ADD COLUMN summary TEXT;
ALTER TABLE incidents ADD COLUMN ai_generated_at TIMESTAMP WITH TIME ZONE;

-- +goose Down
ALTER TABLE incidents DROP COLUMN summary;
ALTER TABLE incidents DROP COLUMN ai_generated_at;
