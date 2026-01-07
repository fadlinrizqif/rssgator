-- +goose Up
CREATE TABLE feed_follows(
id UUID PRIMARY KEY,
created_at TIMESTAMP NOT NULL,
updated_at TIMESTAMP NOT NULL,
user_id UUID NOT NULL,
feed_id UUID NOT NULL,
CONSTRAINT feed_follows_users_fk
  FOREIGN KEY(user_id)
  REFERENCES users(id)
  ON DELETE CASCADE,


CONSTRAINT feed_follows_feeds_fk
  FOREIGN KEY(feed_id)
  REFERENCES feeds(id)
  ON DELETE CASCADE,

UNIQUE (user_id, feed_id)
);

ALTER TABLE feeds
DROP COLUMN user_id;

-- +goose Down
DROP TABLE feed_follows;

ALTER TABLE feeds
ADD COLUMN user_id UUID NOT NULL;

ALTER TABLE feeds
ADD CONSTRAINT feeds_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

