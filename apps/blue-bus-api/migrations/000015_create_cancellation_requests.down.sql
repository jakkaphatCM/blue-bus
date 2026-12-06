DROP TABLE cancellation_requests;

ALTER TABLE bookings
  DROP CONSTRAINT bookings_cancellation_reason_matches_status,
  DROP CONSTRAINT bookings_cancellation_reason_check,
  DROP COLUMN cancellation_reason,
  DROP COLUMN cancelled_at;
