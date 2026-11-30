CREATE TABLE users (
  id            bigserial PRIMARY KEY,
  public_id     char(26)    NOT NULL UNIQUE,
  name          text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
  email         text        NOT NULL UNIQUE CHECK (email = lower(btrim(email))),
  password_hash text,
  google_sub    text        UNIQUE,
  role          text        NOT NULL CHECK (role IN ('customer','admin','staff')),
  status        text        NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
