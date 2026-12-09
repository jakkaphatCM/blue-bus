-- A checkout becomes an order (hold, payment deadline, total, payment
-- attempts) with one booking per trip. Existing bookings each get an order,
-- and every two-leg booking is split: its leg-1 items, copied passengers,
-- tickets and check-in rows move to a new booking in the same order. A
-- refunded payment of a paid order becomes succeeded plus one booking_refunds
-- row per booking, because an attempt can no longer say "refunded" for an
-- order that may be refunded booking by booking.
--
-- One transaction: golang-migrate sends the file as one multi-statement
-- query, which Postgres runs as a single implicit transaction, so any error
-- rolls everything back. (An explicit BEGIN would leave the session aborted
-- on error and break migrate's own cleanup.)

-- 1. New tables and the nullable links.
CREATE TABLE orders (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  hold_id bigint NOT NULL UNIQUE REFERENCES holds(id) ON DELETE CASCADE,
  status text NOT NULL,
  contact_phone text NOT NULL,
  contact_email text NOT NULL,
  expires_at timestamptz NOT NULL,
  total numeric(10,2) NOT NULL,
  paid_at timestamptz,
  cancelled_at timestamptz,
  cancellation_reason text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT orders_status_check CHECK (status IN ('pending_payment','paid','expired','cancelled')),
  CONSTRAINT orders_cancellation_reason_check CHECK (cancellation_reason IN ('customer','replaced','trip_cancelled')),
  CONSTRAINT orders_cancellation_reason_matches_status CHECK ((status = 'cancelled') = (cancellation_reason IS NOT NULL))
);

CREATE TABLE booking_refunds (
  id bigserial PRIMARY KEY,
  booking_id bigint NOT NULL UNIQUE REFERENCES bookings(id) ON DELETE CASCADE,
  payment_id bigint NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
  amount numeric(10,2) NOT NULL CHECK (amount > 0),
  created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE bookings ADD COLUMN order_id bigint REFERENCES orders(id) ON DELETE CASCADE;
ALTER TABLE payments ADD COLUMN order_id bigint REFERENCES orders(id) ON DELETE CASCADE;

-- 2. One order per existing booking (a booking owns its hold, so hold_id maps
-- the booking to its order). A booking that was ever confirmed was paid, even
-- if it was cancelled since; only a never-paid cancel cancels the order.
INSERT INTO orders (public_id, user_id, hold_id, status, contact_phone, contact_email, expires_at,
                    total, paid_at, cancelled_at, cancellation_reason, created_at, updated_at)
SELECT '0' || upper(substr(md5(random()::text || b.id::text), 1, 25)),
       b.user_id,
       b.hold_id,
       s.status,
       b.contact_phone,
       b.contact_email,
       b.expires_at,
       b.total,
       b.confirmed_at,
       CASE WHEN s.status = 'cancelled' THEN b.cancelled_at END,
       CASE WHEN s.status <> 'cancelled' THEN NULL
            WHEN b.cancellation_reason IN ('customer','replaced','trip_cancelled') THEN b.cancellation_reason
            ELSE 'customer' END,
       b.created_at,
       b.updated_at
FROM bookings b
CROSS JOIN LATERAL (
  SELECT CASE
           WHEN b.status IN ('confirmed','completed') OR b.confirmed_at IS NOT NULL THEN 'paid'
           WHEN b.status = 'pending_payment' THEN 'pending_payment'
           WHEN b.status = 'expired' THEN 'expired'
           ELSE 'cancelled'
         END AS status
) s
ORDER BY b.id;

-- 3. Point bookings and payments at their order.
UPDATE bookings b SET order_id = o.id FROM orders o WHERE o.hold_id = b.hold_id;
UPDATE payments p SET order_id = b.order_id FROM bookings b WHERE b.id = p.booking_id;

-- The split below inserts a second booking per order: it can carry no hold
-- (bookings.hold_id is NOT NULL UNIQUE) and a pending one would trip the
-- one-pending-booking index, so both go now rather than in step 7.
DROP INDEX bookings_one_pending_per_user;
DROP INDEX bookings_pending_expires_idx;
ALTER TABLE bookings DROP COLUMN hold_id;

-- 4. Split every two-leg booking.
CREATE FUNCTION pg_temp.bb_reference() RETURNS text AS $$
DECLARE
  alphabet constant text := 'ABCDEFGHJKMNPQRSTUVWXYZ23456789';
  ref text;
BEGIN
  LOOP
    ref := '';
    FOR i IN 1..6 LOOP
      ref := ref || substr(alphabet, 1 + floor(random() * length(alphabet))::int, 1);
    END LOOP;
    EXIT WHEN NOT EXISTS (SELECT 1 FROM bookings WHERE reference = ref);
  END LOOP;
  RETURN ref;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
  src record;
  nb bigint;
BEGIN
  FOR src IN
    SELECT b.* FROM bookings b
    WHERE EXISTS (SELECT 1 FROM booking_items bi WHERE bi.booking_id = b.id AND bi.leg_index = 1)
    ORDER BY b.id
  LOOP
    INSERT INTO bookings (public_id, reference, user_id, order_id, status, contact_phone, contact_email,
                          expires_at, total, confirmed_at, cancelled_at, cancellation_reason,
                          created_at, updated_at)
    VALUES ('0' || upper(substr(md5(random()::text || src.id::text || ':leg1'), 1, 25)),
            pg_temp.bb_reference(), src.user_id, src.order_id, src.status, src.contact_phone,
            src.contact_email, src.expires_at, src.total, src.confirmed_at, src.cancelled_at,
            src.cancellation_reason, src.created_at, src.updated_at)
    RETURNING id INTO nb;

    -- Passengers travelling leg 1 (every passenger of a round trip), same positions.
    INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
    SELECT nb, p.position, p.full_name, p.id_type, p.id_number
    FROM booking_passengers p
    WHERE p.booking_id = src.id
      AND EXISTS (SELECT 1 FROM booking_items bi WHERE bi.passenger_id = p.id AND bi.leg_index = 1)
    ORDER BY p.position;

    UPDATE booking_items bi
       SET booking_id = nb, passenger_id = np.id, leg_index = 0
      FROM booking_passengers op
      JOIN booking_passengers np ON np.booking_id = nb AND np.position = op.position
     WHERE bi.booking_id = src.id AND bi.leg_index = 1 AND op.id = bi.passenger_id;

    -- Tickets follow their item; check-in rows follow their ticket.
    UPDATE tickets tk
       SET booking_id = nb
      FROM booking_items bi
     WHERE bi.id = tk.booking_item_id AND bi.booking_id = nb;
  END LOOP;
END $$;

-- 5. Each booking's total is its own items' prices.
UPDATE bookings b
   SET total = s.total
  FROM (SELECT booking_id, sum(price) AS total FROM booking_items GROUP BY booking_id) s
 WHERE s.booking_id = b.id AND b.total <> s.total;

-- 6. A paid order's refunded attempt becomes succeeded, refunded booking by
-- booking. One attempt per order, and none when the order still has a
-- succeeded one, so the one-succeeded index below holds.
WITH chosen AS (
  SELECT DISTINCT ON (p.order_id) p.id, p.order_id, p.updated_at
  FROM payments p
  JOIN orders o ON o.id = p.order_id
  WHERE o.status = 'paid' AND p.status = 'refunded'
    AND NOT EXISTS (SELECT 1 FROM payments s WHERE s.order_id = p.order_id AND s.status = 'succeeded')
  ORDER BY p.order_id, p.id
), converted AS (
  UPDATE payments p SET status = 'succeeded'
  FROM chosen c WHERE c.id = p.id
  RETURNING p.id, p.order_id, c.updated_at
)
INSERT INTO booking_refunds (booking_id, payment_id, amount, created_at)
SELECT b.id, c.id, b.total, coalesce(b.cancelled_at, c.updated_at)
FROM converted c
JOIN bookings b ON b.order_id = c.order_id
ORDER BY b.id;

-- 7. Tighten and index.
ALTER TABLE bookings ALTER COLUMN order_id SET NOT NULL;
ALTER TABLE payments ALTER COLUMN order_id SET NOT NULL;

DROP INDEX payments_one_pending_per_booking;
DROP INDEX payments_one_succeeded_per_booking;
DROP INDEX payments_booking_idx;
ALTER TABLE payments DROP COLUMN booking_id;

CREATE UNIQUE INDEX orders_one_pending_per_user ON orders (user_id) WHERE status = 'pending_payment';
CREATE INDEX orders_pending_expires_idx ON orders (expires_at) WHERE status = 'pending_payment';
CREATE INDEX orders_user_id_idx ON orders (user_id);
CREATE INDEX bookings_order_idx ON bookings (order_id);
CREATE UNIQUE INDEX payments_one_pending_per_order ON payments (order_id) WHERE status = 'pending';
CREATE UNIQUE INDEX payments_one_succeeded_per_order ON payments (order_id) WHERE status = 'succeeded';
CREATE INDEX payments_order_idx ON payments (order_id);
CREATE INDEX booking_refunds_payment_idx ON booking_refunds (payment_id);

-- A booking has one trip; leg_index stays (always 0) so old reads still work.
ALTER TABLE booking_items ADD CONSTRAINT booking_items_leg_index_zero CHECK (leg_index = 0);
