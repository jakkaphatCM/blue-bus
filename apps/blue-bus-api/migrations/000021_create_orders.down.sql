-- Lossy: refuses when an order has more than one booking (a split round trip cannot be welded back)
-- Otherwise each order's hold and payments go back to its only booking. The
-- order rows (and their status, paid_at and cancellation fields) are dropped;
-- the bookings keep their own copies. Like the up file, this runs as one
-- implicit transaction, so the refusal leaves the schema untouched.
-- golang-migrate still marks version 21 dirty after the refusal: run `migrate force 21` before retrying.

DO $$
DECLARE
  split text;
BEGIN
  SELECT o.public_id INTO split
  FROM orders o
  JOIN bookings b ON b.order_id = o.id
  GROUP BY o.id, o.public_id
  HAVING count(*) > 1
  ORDER BY o.id
  LIMIT 1;
  IF split IS NOT NULL THEN
    RAISE EXCEPTION '000021 down: order % has more than one booking', split;
  END IF;
END $$;

ALTER TABLE bookings ADD COLUMN hold_id bigint REFERENCES holds(id) ON DELETE CASCADE;
UPDATE bookings b SET hold_id = o.hold_id FROM orders o WHERE o.id = b.order_id;
ALTER TABLE bookings ALTER COLUMN hold_id SET NOT NULL;
ALTER TABLE bookings ADD CONSTRAINT bookings_hold_id_key UNIQUE (hold_id);

ALTER TABLE payments ADD COLUMN booking_id bigint REFERENCES bookings(id) ON DELETE CASCADE;
UPDATE payments p SET booking_id = b.id FROM bookings b WHERE b.order_id = p.order_id;
ALTER TABLE payments ALTER COLUMN booking_id SET NOT NULL;

-- A refund is whole-booking again: the attempt itself says refunded.
UPDATE payments p SET status = 'refunded'
WHERE p.status = 'succeeded'
  AND EXISTS (SELECT 1 FROM booking_refunds r WHERE r.payment_id = p.id);

CREATE UNIQUE INDEX bookings_one_pending_per_user ON bookings (user_id) WHERE status = 'pending_payment';
CREATE INDEX bookings_pending_expires_idx ON bookings (expires_at) WHERE status = 'pending_payment';
CREATE UNIQUE INDEX payments_one_pending_per_booking ON payments (booking_id) WHERE status = 'pending';
CREATE UNIQUE INDEX payments_one_succeeded_per_booking ON payments (booking_id) WHERE status = 'succeeded';
CREATE INDEX payments_booking_idx ON payments (booking_id);

ALTER TABLE booking_items DROP CONSTRAINT booking_items_leg_index_zero;
DROP TABLE booking_refunds;
ALTER TABLE payments DROP COLUMN order_id;
ALTER TABLE bookings DROP COLUMN order_id;
DROP TABLE orders;
