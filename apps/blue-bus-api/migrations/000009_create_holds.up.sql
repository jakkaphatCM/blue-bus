CREATE TABLE holds (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  status text NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT holds_status_check CHECK (status IN ('active','released','expired','converted'))
);

CREATE UNIQUE INDEX holds_one_active_per_user ON holds (user_id) WHERE status = 'active';
CREATE INDEX holds_active_expires_idx ON holds (expires_at) WHERE status = 'active';
