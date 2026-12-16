-- Refresh-token reuse detection (SEC-06): the token rotated out last and when.
-- A session is one token family; presenting its previous token long after the
-- rotation means two holders, and the session is revoked.
ALTER TABLE sessions
    ADD COLUMN previous_refresh_token_hash bytea NULL,
    ADD COLUMN rotated_at timestamptz NULL;
CREATE INDEX sessions_previous_refresh_token_hash_idx ON sessions (previous_refresh_token_hash)
    WHERE previous_refresh_token_hash IS NOT NULL;
