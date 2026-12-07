ALTER TABLE trips ADD COLUMN schedule_override boolean NOT NULL DEFAULT false;

ALTER TABLE bookings
  DROP CONSTRAINT bookings_cancellation_reason_check,
  ADD CONSTRAINT bookings_cancellation_reason_check
    CHECK (cancellation_reason IN ('customer','replaced','request_approved','admin','trip_cancelled'));

CREATE TABLE email_outbox (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  kind text NOT NULL CHECK (kind IN ('trip_cancelled','trip_time_changed')),
  to_email text NOT NULL,
  booking_id bigint REFERENCES bookings(id) ON DELETE SET NULL,
  payload jsonb NOT NULL,
  next_at timestamptz NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  delivered_at timestamptz,
  last_error text,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_outbox_due_idx ON email_outbox (next_at) WHERE delivered_at IS NULL;
