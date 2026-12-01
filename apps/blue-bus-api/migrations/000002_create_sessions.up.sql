CREATE TABLE sessions (
  id                  bigserial PRIMARY KEY,
  public_id           char(26)    NOT NULL UNIQUE,
  user_id             bigint      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  refresh_token_hash  bytea       NOT NULL UNIQUE,
  expires_at          timestamptz NOT NULL,
  absolute_expires_at timestamptz NOT NULL,
  revoked_at          timestamptz,
  last_used_at        timestamptz NOT NULL DEFAULT now(),
  user_agent          text        NOT NULL DEFAULT '',
  ip                  text        NOT NULL DEFAULT '',
  created_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_active_idx ON sessions (user_id) WHERE revoked_at IS NULL;
