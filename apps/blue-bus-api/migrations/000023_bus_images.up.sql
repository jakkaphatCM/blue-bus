-- Bus photos (up to 3 per bus, kept in the object store) and the queue of
-- stored objects waiting to be deleted.
CREATE TABLE bus_images (
  id           bigserial   PRIMARY KEY,
  public_id    char(26)    NOT NULL UNIQUE,
  bus_id       bigint      NOT NULL REFERENCES buses(id) ON DELETE CASCADE,
  position     smallint    NOT NULL CHECK (position BETWEEN 1 AND 3),
  object_key   text        NOT NULL UNIQUE,
  content_type text        NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  size_bytes   integer     NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT bus_images_bus_position UNIQUE (bus_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX bus_images_bus_id_idx ON bus_images (bus_id);

CREATE TABLE object_deletions (
  id           bigserial   PRIMARY KEY,
  object_key   text        NOT NULL UNIQUE,
  next_at      timestamptz NOT NULL,
  attempts     integer     NOT NULL DEFAULT 0,
  leased_until timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX object_deletions_next_at_idx ON object_deletions (next_at);
