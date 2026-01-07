-- +goose Up
ALTER TABLE feeds
ADD CONSTRAINT feeds_pkey PRIMARY KEY (id);


-- +goose Down
ALTER TABLE feeds
DROP CONSTRAINT feeds_pkey PRIMARY KEY (id);
