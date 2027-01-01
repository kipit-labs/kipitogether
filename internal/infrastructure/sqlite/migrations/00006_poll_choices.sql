-- +goose Up
-- What an option is in a poll of choices, '' in the others.
ALTER TABLE poll_options ADD COLUMN text TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE poll_options DROP COLUMN text;
