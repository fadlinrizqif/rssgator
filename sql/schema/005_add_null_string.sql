-- +goose Up
ALTER TABLE feeds
ALTER COLUMN author_name SET NOT NULL;

-- +goose Down
ALTER TABLE feeds
ALTER COLUMN author_name DROP NOT NULL;
