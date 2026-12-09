-- Assertions for migration 000021, run after 000021_fixture.sql and
-- `migrate up` with `psql -v ON_ERROR_STOP=1`. Each block raises on failure.

-- Counts: 5 orders, 7 bookings (K1 and K2 are split in two).
DO $$
DECLARE n_orders int; n_bookings int;
BEGIN
  SELECT count(*) INTO n_orders FROM orders;
  SELECT count(*) INTO n_bookings FROM bookings;
  IF n_orders <> 5 OR n_bookings <> 7 THEN
    RAISE EXCEPTION 'expected 5 orders and 7 bookings, got % and %', n_orders, n_bookings;
  END IF;
END $$;

-- K1's order: paid, total 2600.00, paid_at = the old confirmed_at.
DO $$
DECLARE o record;
BEGIN
  SELECT o2.* INTO o FROM orders o2 JOIN users u ON u.id = o2.user_id WHERE u.email = 'k1@fixture21.test';
  IF o.status IS DISTINCT FROM 'paid' OR o.total IS DISTINCT FROM 2600.00::numeric THEN
    RAISE EXCEPTION 'K1 order: status % total %', o.status, o.total;
  END IF;
  IF o.paid_at IS NULL OR EXISTS (
       SELECT 1 FROM bookings b WHERE b.order_id = o.id AND b.confirmed_at IS DISTINCT FROM o.paid_at) THEN
    RAISE EXCEPTION 'K1 order: paid_at % does not match its bookings'' confirmed_at', o.paid_at;
  END IF;
END $$;

-- K1's two bookings: 1300.00 each, 2 passengers copied, 2 items on one trip,
-- 2 tickets, distinct references from the alphabet, 26-character public IDs.
DO $$
DECLARE
  oid bigint;
  b record;
  n int := 0;
BEGIN
  SELECT o.id INTO oid FROM orders o JOIN users u ON u.id = o.user_id WHERE u.email = 'k1@fixture21.test';
  FOR b IN SELECT * FROM bookings WHERE order_id = oid ORDER BY id LOOP
    n := n + 1;
    IF b.total <> 1300.00 THEN
      RAISE EXCEPTION 'K1 booking %: total %', b.reference, b.total;
    END IF;
    IF b.status <> 'confirmed' THEN
      RAISE EXCEPTION 'K1 booking %: status %', b.reference, b.status;
    END IF;
    IF (SELECT count(*) FROM booking_passengers WHERE booking_id = b.id) <> 2
       OR NOT EXISTS (SELECT 1 FROM booking_passengers WHERE booking_id = b.id AND position = 1
                      AND full_name = 'Somchai Jaidee' AND id_type = 'national_id' AND id_number = '1101700203451')
       OR NOT EXISTS (SELECT 1 FROM booking_passengers WHERE booking_id = b.id AND position = 2
                      AND full_name = 'Jane Doe' AND id_type = 'passport' AND id_number = 'AA1234567') THEN
      RAISE EXCEPTION 'K1 booking %: passengers not copied', b.reference;
    END IF;
    IF (SELECT count(*) FROM booking_items WHERE booking_id = b.id) <> 2
       OR (SELECT count(DISTINCT trip_id) FROM booking_items WHERE booking_id = b.id) <> 1 THEN
      RAISE EXCEPTION 'K1 booking %: expected 2 items on one trip', b.reference;
    END IF;
    IF EXISTS (SELECT 1 FROM booking_items bi JOIN booking_passengers p ON p.id = bi.passenger_id
               WHERE bi.booking_id = b.id AND p.booking_id <> b.id) THEN
      RAISE EXCEPTION 'K1 booking %: an item points at another booking''s passenger', b.reference;
    END IF;
    IF (SELECT count(*) FROM tickets tk JOIN booking_items bi ON bi.id = tk.booking_item_id
        WHERE tk.booking_id = b.id AND bi.booking_id = b.id) <> 2
       OR (SELECT count(*) FROM tickets WHERE booking_id = b.id) <> 2 THEN
      RAISE EXCEPTION 'K1 booking %: expected 2 tickets on its own items', b.reference;
    END IF;
    IF b.reference !~ '^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{6}$' THEN
      RAISE EXCEPTION 'K1 booking: reference % outside the alphabet', b.reference;
    END IF;
    IF char_length(b.public_id) <> 26 OR b.public_id !~ '^[0-9A-Z]{26}$' THEN
      RAISE EXCEPTION 'K1 booking %: public_id % is not 26 characters', b.reference, b.public_id;
    END IF;
  END LOOP;
  IF n <> 2 THEN
    RAISE EXCEPTION 'K1: expected 2 bookings, got %', n;
  END IF;
  IF (SELECT count(DISTINCT reference) FROM bookings WHERE order_id = oid) <> 2
     OR (SELECT count(DISTINCT public_id) FROM bookings WHERE order_id = oid) <> 2 THEN
    RAISE EXCEPTION 'K1: references or public IDs are not distinct';
  END IF;
  IF (SELECT count(DISTINCT bi.trip_id) FROM booking_items bi JOIN bookings bk ON bk.id = bi.booking_id
      WHERE bk.order_id = oid) <> 2 THEN
    RAISE EXCEPTION 'K1: the two bookings should be on two different trips';
  END IF;
END $$;

-- K1's check-in row: its ticket now belongs to the new (copied) booking, on the check-in's trip.
DO $$
DECLARE ok boolean;
BEGIN
  SELECT b.reference <> 'FXKAAA' AND bi.trip_id = ci.trip_id AND bi.booking_id = tk.booking_id
    INTO ok
  FROM ticket_check_ins ci
  JOIN tickets tk ON tk.id = ci.ticket_id
  JOIN booking_items bi ON bi.id = tk.booking_item_id
  JOIN bookings b ON b.id = tk.booking_id;
  IF ok IS DISTINCT FROM true THEN
    RAISE EXCEPTION 'K1: the checked-in ticket did not move to the new booking';
  END IF;
END $$;

-- Every payment's order is its old booking's order (idempotency_key starts with that reference).
DO $$
DECLARE bad int;
BEGIN
  SELECT count(*) INTO bad
  FROM payments p
  WHERE p.order_id IS DISTINCT FROM
        (SELECT b.order_id FROM bookings b WHERE b.reference = split_part(p.idempotency_key, '-', 1));
  IF bad <> 0 OR (SELECT count(*) FROM payments) <> 5 THEN
    RAISE EXCEPTION 'payments: % rows point at the wrong order', bad;
  END IF;
END $$;

-- K2: payment succeeded again, two 1300.00 refunds summing to it, request on the leg-0 booking.
DO $$
DECLARE
  oid bigint;
  pay record;
  n int;
  s numeric;
  ord record;
BEGIN
  SELECT o.id INTO oid FROM orders o JOIN users u ON u.id = o.user_id WHERE u.email = 'k2@fixture21.test';
  SELECT * INTO ord FROM orders WHERE id = oid;
  IF ord.status <> 'paid' OR ord.cancellation_reason IS NOT NULL THEN
    RAISE EXCEPTION 'K2 order: status % reason %', ord.status, ord.cancellation_reason;
  END IF;
  SELECT * INTO pay FROM payments WHERE order_id = oid;
  IF pay.status <> 'succeeded' THEN
    RAISE EXCEPTION 'K2 payment: status %', pay.status;
  END IF;
  SELECT count(*), sum(r.amount) INTO n, s FROM booking_refunds r
  JOIN bookings b ON b.id = r.booking_id WHERE b.order_id = oid AND r.payment_id = pay.id;
  IF n <> 2 OR s <> pay.amount OR EXISTS (
       SELECT 1 FROM booking_refunds r JOIN bookings b ON b.id = r.booking_id
       WHERE b.order_id = oid AND r.amount <> 1300.00) THEN
    RAISE EXCEPTION 'K2 refunds: % rows summing to % (payment %)', n, s, pay.amount;
  END IF;
  IF (SELECT count(*) FROM booking_refunds) <> 2 THEN
    RAISE EXCEPTION 'only K2 should have refunds';
  END IF;
  IF EXISTS (SELECT 1 FROM bookings WHERE order_id = oid
             AND (status <> 'cancelled' OR cancellation_reason <> 'request_approved')) THEN
    RAISE EXCEPTION 'K2 bookings: not both cancelled request_approved';
  END IF;
  IF NOT EXISTS (
       SELECT 1 FROM cancellation_requests cr JOIN bookings b ON b.id = cr.booking_id
       WHERE b.order_id = oid AND b.reference = 'FXKBBB' AND cr.status = 'approved') THEN
    RAISE EXCEPTION 'K2: the cancellation request is not on the leg-0 booking';
  END IF;
END $$;

-- K3 pending, K4 expired, K5 cancelled customer.
DO $$
DECLARE o record; bexp timestamptz;
BEGIN
  SELECT o2.* INTO o FROM orders o2 JOIN users u ON u.id = o2.user_id WHERE u.email = 'k3@fixture21.test';
  SELECT expires_at INTO bexp FROM bookings WHERE reference = 'FXKCCC';
  IF o.status IS DISTINCT FROM 'pending_payment' OR o.expires_at IS DISTINCT FROM bexp
     OR o.paid_at IS NOT NULL OR o.total IS DISTINCT FROM 650.00::numeric THEN
    RAISE EXCEPTION 'K3 order: status % expires_at % (booking %)', o.status, o.expires_at, bexp;
  END IF;
  IF o.hold_id IS DISTINCT FROM (SELECT h.id FROM holds h WHERE h.public_id = rpad('01FXK3HLD', 26, '0')) THEN
    RAISE EXCEPTION 'K3 order: hold not carried over';
  END IF;

  SELECT o2.* INTO o FROM orders o2 JOIN users u ON u.id = o2.user_id WHERE u.email = 'k4@fixture21.test';
  IF o.status IS DISTINCT FROM 'expired' OR o.paid_at IS NOT NULL THEN
    RAISE EXCEPTION 'K4 order: status %', o.status;
  END IF;

  SELECT o2.* INTO o FROM orders o2 JOIN users u ON u.id = o2.user_id WHERE u.email = 'k5@fixture21.test';
  IF o.status IS DISTINCT FROM 'cancelled' OR o.cancellation_reason IS DISTINCT FROM 'customer'
     OR o.cancelled_at IS NULL THEN
    RAISE EXCEPTION 'K5 order: status % reason %', o.status, o.cancellation_reason;
  END IF;
END $$;

-- Every item is leg 0 and every booking has items on exactly one trip.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM booking_items WHERE leg_index <> 0) THEN
    RAISE EXCEPTION 'a booking_items row still has leg_index <> 0';
  END IF;
  IF EXISTS (SELECT 1 FROM bookings b
             WHERE (SELECT count(DISTINCT trip_id) FROM booking_items bi WHERE bi.booking_id = b.id) <> 1) THEN
    RAISE EXCEPTION 'a booking does not have items on exactly one trip';
  END IF;
  IF EXISTS (SELECT 1 FROM bookings b
             WHERE b.total <> (SELECT sum(price) FROM booking_items bi WHERE bi.booking_id = b.id)) THEN
    RAISE EXCEPTION 'a booking total is not the sum of its items';
  END IF;
END $$;

-- Schema: old columns and indexes gone, new ones in place.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.columns
             WHERE table_name = 'bookings' AND column_name = 'hold_id')
     OR EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'payments' AND column_name = 'booking_id') THEN
    RAISE EXCEPTION 'bookings.hold_id or payments.booking_id still exists';
  END IF;
  IF (SELECT count(*) FROM pg_indexes WHERE indexname IN (
        'orders_one_pending_per_user', 'orders_pending_expires_idx', 'orders_user_id_idx',
        'bookings_order_idx', 'payments_one_pending_per_order', 'payments_one_succeeded_per_order',
        'payments_order_idx', 'booking_refunds_payment_idx')) <> 8 THEN
    RAISE EXCEPTION 'a new index is missing';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_indexes WHERE indexname IN (
        'bookings_one_pending_per_user', 'bookings_pending_expires_idx',
        'payments_one_pending_per_booking', 'payments_one_succeeded_per_booking', 'payments_booking_idx')) THEN
    RAISE EXCEPTION 'an old index is still there';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'booking_items_leg_index_zero')
     OR NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'orders_cancellation_reason_matches_status') THEN
    RAISE EXCEPTION 'a new CHECK is missing';
  END IF;
  IF (SELECT is_nullable FROM information_schema.columns WHERE table_name = 'bookings' AND column_name = 'order_id') <> 'NO'
     OR (SELECT is_nullable FROM information_schema.columns WHERE table_name = 'payments' AND column_name = 'order_id') <> 'NO' THEN
    RAISE EXCEPTION 'order_id columns must be NOT NULL';
  END IF;
END $$;

SELECT '000021 assertions passed' AS result;
