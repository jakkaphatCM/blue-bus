DROP INDEX IF EXISTS sessions_previous_refresh_token_hash_idx;
ALTER TABLE sessions
    DROP COLUMN rotated_at,
    DROP COLUMN previous_refresh_token_hash;
