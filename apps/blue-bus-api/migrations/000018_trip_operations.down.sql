DROP TABLE email_outbox;

UPDATE bookings SET cancellation_reason = 'admin' WHERE cancellation_reason = 'trip_cancelled';

ALTER TABLE bookings
  DROP CONSTRAINT bookings_cancellation_reason_check,
  ADD CONSTRAINT bookings_cancellation_reason_check
    CHECK (cancellation_reason IN ('customer','replaced','request_approved','admin'));

ALTER TABLE trips DROP COLUMN schedule_override;
