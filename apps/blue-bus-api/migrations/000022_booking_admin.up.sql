-- Admin booking management: who cancelled a booking, the Admin's note on an
-- Admin cancel, the admin-cancel email kind and the admin list order.
ALTER TABLE bookings
  ADD COLUMN cancelled_by bigint REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN cancellation_note text;

ALTER TABLE bookings
  ADD CONSTRAINT bookings_cancellation_note_admin_only
    CHECK (cancellation_note IS NULL OR (cancellation_reason = 'admin' AND char_length(cancellation_note) BETWEEN 1 AND 500));

-- The customer cancelled (unpaid cancel) or replaced the order themselves.
UPDATE bookings SET cancelled_by = user_id
 WHERE status = 'cancelled' AND cancellation_reason IN ('customer','replaced');

-- An approved request names the Admin who approved it. A booking has at most
-- one approved request (approval cancels it).
UPDATE bookings b SET cancelled_by = r.decided_by
  FROM cancellation_requests r
 WHERE r.booking_id = b.id AND r.status = 'approved'
   AND b.status = 'cancelled' AND b.cancellation_reason = 'request_approved';

-- trip_cancelled and admin stay NULL: the acting Admin was never recorded.

ALTER TABLE email_outbox
  DROP CONSTRAINT email_outbox_kind_check,
  ADD CONSTRAINT email_outbox_kind_check
    CHECK (kind IN ('trip_cancelled','trip_time_changed','booking_cancelled_by_admin'));

CREATE INDEX bookings_created_idx ON bookings (created_at DESC, id DESC);
