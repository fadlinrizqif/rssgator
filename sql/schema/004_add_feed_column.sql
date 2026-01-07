-- +goose Up
ALTER TABLE feeds
ADD COLUMN author_name TEXT;

-- +goose Down
ALTER TABLE feeds
DROP COLUMN author_name;
