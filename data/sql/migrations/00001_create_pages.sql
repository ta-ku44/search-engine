-- +goose Up
CREATE SEQUENCE pages_seq;

CREATE TABLE pages (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  url          TEXT NOT NULL UNIQUE,
  title        TEXT NOT NULL,
  body         TEXT NOT NULL,
  content_hash TEXT NOT NULL,
  fetched_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  seq          BIGINT NOT NULL DEFAULT nextval('pages_seq')
);

CREATE INDEX pages_seq_idx ON pages (seq);

-- +goose Down
DROP TABLE pages;
DROP SEQUENCE pages_seq;
