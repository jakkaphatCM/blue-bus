ALTER TABLE bookings ADD COLUMN confirmed_at timestamptz;

CREATE TABLE payments (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  booking_id bigint NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  idempotency_key text NOT NULL,
  amount numeric(10,2) NOT NULL,
  status text NOT NULL,
  outcome text NOT NULL,
  failure_reason text,
  duplicate_callback boolean NOT NULL DEFAULT false,
  late_callback boolean NOT NULL DEFAULT false,
  callback_due_at timestamptz NOT NULL,
  callback_delivered_at timestamptz,
  callback_attempts integer NOT NULL DEFAULT 0,
  callback_next_at timestamptz NOT NULL,
  resolved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payments_status_check CHECK (status IN ('pending','succeeded','failed','refund_required','refunded')),
  CONSTRAINT payments_outcome_check CHECK (outcome IN ('success','failure')),
  CONSTRAINT payments_failure_reason_check CHECK (failure_reason IS NULL OR failure_reason IN ('card_declined','insufficient_funds','bank_unavailable')),
  CONSTRAINT payments_user_idempotency_key UNIQUE (user_id, idempotency_key)
);

CREATE UNIQUE INDEX payments_one_pending_per_booking ON payments (booking_id) WHERE status = 'pending';
CREATE UNIQUE INDEX payments_one_succeeded_per_booking ON payments (booking_id) WHERE status = 'succeeded';
CREATE INDEX payments_callback_next_idx ON payments (callback_next_at) WHERE callback_delivered_at IS NULL;
CREATE INDEX payments_booking_idx ON payments (booking_id);

CREATE TABLE tickets (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  booking_id bigint NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  booking_item_id bigint NOT NULL UNIQUE REFERENCES booking_items(id) ON DELETE CASCADE,
  status text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT tickets_status_check CHECK (status IN ('valid','used','cancelled','expired'))
);

CREATE INDEX tickets_booking_idx ON tickets (booking_id);
