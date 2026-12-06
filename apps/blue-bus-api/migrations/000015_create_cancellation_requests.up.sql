ALTER TABLE bookings
  ADD COLUMN cancelled_at timestamptz,
  ADD COLUMN cancellation_reason text,
  ADD CONSTRAINT bookings_cancellation_reason_check
    CHECK (cancellation_reason IN ('customer','replaced','request_approved','admin'));

-- B6 (replacing a pending booking) was the only path to cancelled so far.
UPDATE bookings
   SET cancellation_reason = 'replaced', cancelled_at = updated_at
 WHERE status = 'cancelled';

ALTER TABLE bookings
  ADD CONSTRAINT bookings_cancellation_reason_matches_status
    CHECK ((status = 'cancelled') = (cancellation_reason IS NOT NULL));

CREATE TABLE cancellation_requests (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  booking_id bigint NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  reason text NOT NULL,
  note text,
  status text NOT NULL,
  decided_by bigint REFERENCES users(id) ON DELETE SET NULL,
  decision_note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  decided_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT cancellation_requests_reason_check CHECK (reason IN ('change_of_plans','illness_emergency','wrong_booking','other')),
  CONSTRAINT cancellation_requests_note_length CHECK (note IS NULL OR char_length(note) <= 500),
  CONSTRAINT cancellation_requests_other_needs_note CHECK (reason <> 'other' OR note IS NOT NULL),
  CONSTRAINT cancellation_requests_status_check CHECK (status IN ('pending','approved','rejected','withdrawn')),
  CONSTRAINT cancellation_requests_rejected_needs_note CHECK (status <> 'rejected' OR decision_note IS NOT NULL)
);

CREATE UNIQUE INDEX cancellation_requests_one_pending ON cancellation_requests (booking_id) WHERE status = 'pending';
CREATE INDEX cancellation_requests_status_booking_idx ON cancellation_requests (status, booking_id);
CREATE INDEX cancellation_requests_user_idx ON cancellation_requests (user_id);
