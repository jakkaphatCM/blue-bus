DROP INDEX bookings_created_idx;

DELETE FROM email_outbox WHERE kind = 'booking_cancelled_by_admin';

ALTER TABLE email_outbox
  DROP CONSTRAINT email_outbox_kind_check,
  ADD CONSTRAINT email_outbox_kind_check
    CHECK (kind IN ('trip_cancelled','trip_time_changed'));

ALTER TABLE bookings
  DROP CONSTRAINT bookings_cancellation_note_admin_only,
  DROP COLUMN cancellation_note,
  DROP COLUMN cancelled_by;
