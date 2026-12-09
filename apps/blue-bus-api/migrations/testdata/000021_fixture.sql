-- Fixture for migration 000021 (orders, booking refunds, split two-leg
-- bookings). Run at version 20 on a DB seeded by `go run ./cmd/app seed
-- --days 3`, then `migrate up`, then 000021_assert.sql. golang-migrate reads
-- only the top migrations directory, so testdata/ is never applied.
--
-- Cases (one customer each, booking reference in brackets):
--   K1 [FXKAAA] paid round trip, 2 passengers, 2600.00, 4 tickets, one leg-1
--               ticket checked in, succeeded payment of 2600.00
--   K2 [FXKBBB] paid round trip, 2 passengers, 2600.00, cancelled
--               request_approved, payment refunded, request approved
--   K3 [FXKCCC] pending one-way with a pending attempt
--   K4 [FXKDDD] expired one-way with a refund_required attempt
--   K5 [FXKEEE] never-paid one-way cancelled by the customer (failed attempt)
-- A payment's idempotency_key starts with its booking's reference, so the
-- assertions can find the old booking after payments.booking_id is gone.

DO $$
DECLARE
  trip_a bigint; -- A -> B, tomorrow (Bangkok)
  trip_b bigint; -- B -> A, the day after
  trip_c bigint; -- a third trip, one-way cases
  staff_id bigint;
  admin_id bigint;
  u bigint;
  h bigint;
  bk bigint;
  p1 bigint;
  p2 bigint;
  i bigint;
  t bigint;
  pay bigint;
  ts timestamptz := now() - interval '2 hours';
BEGIN
  SELECT a.id, b.id INTO trip_a, trip_b
  FROM trips a
  JOIN routes ra ON ra.id = a.route_id
  JOIN routes rb ON rb.origin_station_id = ra.destination_station_id
                AND rb.destination_station_id = ra.origin_station_id
  JOIN trips b ON b.route_id = rb.id
  WHERE a.status = 'scheduled' AND b.status = 'scheduled'
    AND (a.departure_at AT TIME ZONE 'Asia/Bangkok')::date = (now() AT TIME ZONE 'Asia/Bangkok')::date + 1
    AND (b.departure_at AT TIME ZONE 'Asia/Bangkok')::date = (now() AT TIME ZONE 'Asia/Bangkok')::date + 2
  ORDER BY a.id, b.id
  LIMIT 1;
  IF trip_b IS NULL THEN
    RAISE EXCEPTION 'fixture: no A->B / B->A trip pair on days 1 and 2 (seed --days 3 first)';
  END IF;

  SELECT id INTO trip_c FROM trips
  WHERE status = 'scheduled' AND id NOT IN (trip_a, trip_b)
    AND departure_at > now() + interval '1 day'
  ORDER BY id LIMIT 1;

  INSERT INTO users (public_id, name, email, password_hash, role, staff_preset)
  VALUES (rpad('01FXSTAFF', 26, '0'), 'Fixture Staff', 'staff@fixture21.test', 'x', 'staff', 'checker')
  RETURNING id INTO staff_id;
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXADMN', 26, '0'), 'Fixture Admin', 'admin@fixture21.test', 'x', 'admin')
  RETURNING id INTO admin_id;

  ---------------------------------------------------------------- K1
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXK1USR', 26, '0'), 'K1 Customer', 'k1@fixture21.test', 'x', 'customer')
  RETURNING id INTO u;
  INSERT INTO holds (public_id, user_id, expires_at, status, created_at, updated_at)
  VALUES (rpad('01FXK1HLD', 26, '0'), u, ts + interval '10 minutes', 'converted', ts, ts)
  RETURNING id INTO h;
  INSERT INTO bookings (public_id, reference, user_id, hold_id, status, contact_phone, contact_email,
                        expires_at, total, confirmed_at, created_at, updated_at)
  VALUES (rpad('01FXK1BKG', 26, '0'), 'FXKAAA', u, h, 'confirmed', '0811111111', 'k1@fixture21.test',
          ts + interval '10 minutes', 2600.00, ts + interval '3 minutes', ts, ts + interval '3 minutes')
  RETURNING id INTO bk;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 1, 'Somchai Jaidee', 'national_id', '1101700203451') RETURNING id INTO p1;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 2, 'Jane Doe', 'passport', 'AA1234567') RETURNING id INTO p2;

  UPDATE trip_seats SET status = 'booked'
  WHERE (trip_id = trip_a OR trip_id = trip_b) AND seat_no IN ('1A', '1B');

  INSERT INTO booking_items (booking_id, passenger_id, trip_id, trip_seat_id, seat_no, leg_index, price)
  SELECT bk, CASE s.seat_no WHEN '1A' THEN p1 ELSE p2 END, s.trip_id, s.id, s.seat_no,
         CASE WHEN s.trip_id = trip_a THEN 0 ELSE 1 END, 650.00
  FROM trip_seats s
  WHERE (s.trip_id = trip_a OR s.trip_id = trip_b) AND s.seat_no IN ('1A', '1B');

  INSERT INTO tickets (public_id, booking_id, booking_item_id, status, created_at, updated_at)
  SELECT rpad('01FXK1T' || bi.leg_index || bi.seat_no, 26, '0'), bk, bi.id,
         CASE WHEN bi.leg_index = 1 AND bi.seat_no = '1A' THEN 'used' ELSE 'valid' END,
         ts + interval '3 minutes', ts + interval '3 minutes'
  FROM booking_items bi WHERE bi.booking_id = bk;

  SELECT tk.id INTO t FROM tickets tk JOIN booking_items bi ON bi.id = tk.booking_item_id
  WHERE bi.booking_id = bk AND bi.leg_index = 1 AND bi.seat_no = '1A';
  INSERT INTO ticket_check_ins (ticket_id, trip_id, staff_user_id, method, checked_in_at)
  VALUES (t, trip_b, staff_id, 'qr', now() - interval '5 minutes');

  INSERT INTO payments (public_id, booking_id, user_id, idempotency_key, amount, status, outcome,
                        callback_due_at, callback_delivered_at, callback_attempts, callback_next_at,
                        resolved_at, created_at, updated_at)
  VALUES (rpad('01FXK1PAY', 26, '0'), bk, u, 'FXKAAA-1', 2600.00, 'succeeded', 'success',
          ts + interval '1 minute', ts + interval '3 minutes', 1, ts + interval '1 minute',
          ts + interval '3 minutes', ts, ts + interval '3 minutes');

  ---------------------------------------------------------------- K2
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXK2USR', 26, '0'), 'K2 Customer', 'k2@fixture21.test', 'x', 'customer')
  RETURNING id INTO u;
  INSERT INTO holds (public_id, user_id, expires_at, status, created_at, updated_at)
  VALUES (rpad('01FXK2HLD', 26, '0'), u, ts + interval '10 minutes', 'converted', ts, ts)
  RETURNING id INTO h;
  INSERT INTO bookings (public_id, reference, user_id, hold_id, status, contact_phone, contact_email,
                        expires_at, total, confirmed_at, cancelled_at, cancellation_reason,
                        created_at, updated_at)
  VALUES (rpad('01FXK2BKG', 26, '0'), 'FXKBBB', u, h, 'cancelled', '0822222222', 'k2@fixture21.test',
          ts + interval '10 minutes', 2600.00, ts + interval '3 minutes', ts + interval '1 hour',
          'request_approved', ts, ts + interval '1 hour')
  RETURNING id INTO bk;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 1, 'Malee Srisuk', 'national_id', '3100600123456') RETURNING id INTO p1;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 2, 'John Smith', 'passport', 'BB7654321') RETURNING id INTO p2;

  -- Seats 2A/2B were released on approval, so they stay available.
  INSERT INTO booking_items (booking_id, passenger_id, trip_id, trip_seat_id, seat_no, leg_index, price)
  SELECT bk, CASE s.seat_no WHEN '2A' THEN p1 ELSE p2 END, s.trip_id, s.id, s.seat_no,
         CASE WHEN s.trip_id = trip_a THEN 0 ELSE 1 END, 650.00
  FROM trip_seats s
  WHERE (s.trip_id = trip_a OR s.trip_id = trip_b) AND s.seat_no IN ('2A', '2B');

  INSERT INTO tickets (public_id, booking_id, booking_item_id, status, created_at, updated_at)
  SELECT rpad('01FXK2T' || bi.leg_index || bi.seat_no, 26, '0'), bk, bi.id, 'cancelled',
         ts + interval '3 minutes', ts + interval '1 hour'
  FROM booking_items bi WHERE bi.booking_id = bk;

  INSERT INTO payments (public_id, booking_id, user_id, idempotency_key, amount, status, outcome,
                        callback_due_at, callback_delivered_at, callback_attempts, callback_next_at,
                        resolved_at, created_at, updated_at)
  VALUES (rpad('01FXK2PAY', 26, '0'), bk, u, 'FXKBBB-1', 2600.00, 'refunded', 'success',
          ts + interval '1 minute', ts + interval '3 minutes', 1, ts + interval '1 minute',
          ts + interval '3 minutes', ts, ts + interval '1 hour');

  INSERT INTO cancellation_requests (public_id, booking_id, user_id, reason, status, decided_by,
                                     created_at, decided_at, updated_at)
  VALUES (rpad('01FXK2REQ', 26, '0'), bk, u, 'change_of_plans', 'approved', admin_id,
          ts + interval '30 minutes', ts + interval '1 hour', ts + interval '1 hour');

  ---------------------------------------------------------------- K3
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXK3USR', 26, '0'), 'K3 Customer', 'k3@fixture21.test', 'x', 'customer')
  RETURNING id INTO u;
  INSERT INTO holds (public_id, user_id, expires_at, status, created_at, updated_at)
  VALUES (rpad('01FXK3HLD', 26, '0'), u, now() + interval '8 minutes', 'converted', now(), now())
  RETURNING id INTO h;
  INSERT INTO bookings (public_id, reference, user_id, hold_id, status, contact_phone, contact_email,
                        expires_at, total)
  VALUES (rpad('01FXK3BKG', 26, '0'), 'FXKCCC', u, h, 'pending_payment', '0833333333', 'k3@fixture21.test',
          now() + interval '8 minutes', 650.00)
  RETURNING id INTO bk;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 1, 'Pending Person', 'national_id', '1100100100101') RETURNING id INTO p1;
  UPDATE trip_seats SET hold_id = h, held_until = now() + interval '8 minutes'
  WHERE trip_id = trip_c AND seat_no = '3A';
  INSERT INTO booking_items (booking_id, passenger_id, trip_id, trip_seat_id, seat_no, leg_index, price)
  SELECT bk, p1, s.trip_id, s.id, s.seat_no, 0, 650.00
  FROM trip_seats s WHERE s.trip_id = trip_c AND s.seat_no = '3A';
  INSERT INTO payments (public_id, booking_id, user_id, idempotency_key, amount, status, outcome,
                        callback_due_at, callback_next_at)
  VALUES (rpad('01FXK3PAY', 26, '0'), bk, u, 'FXKCCC-1', 650.00, 'pending', 'success',
          now() + interval '2 seconds', now() + interval '2 seconds');

  ---------------------------------------------------------------- K4
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXK4USR', 26, '0'), 'K4 Customer', 'k4@fixture21.test', 'x', 'customer')
  RETURNING id INTO u;
  INSERT INTO holds (public_id, user_id, expires_at, status, created_at, updated_at)
  VALUES (rpad('01FXK4HLD', 26, '0'), u, ts + interval '10 minutes', 'converted', ts, ts)
  RETURNING id INTO h;
  INSERT INTO bookings (public_id, reference, user_id, hold_id, status, contact_phone, contact_email,
                        expires_at, total, created_at, updated_at)
  VALUES (rpad('01FXK4BKG', 26, '0'), 'FXKDDD', u, h, 'expired', '0844444444', 'k4@fixture21.test',
          ts + interval '10 minutes', 650.00, ts, ts + interval '10 minutes')
  RETURNING id INTO bk;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 1, 'Late Payer', 'passport', 'CC1112223') RETURNING id INTO p1;
  INSERT INTO booking_items (booking_id, passenger_id, trip_id, trip_seat_id, seat_no, leg_index, price)
  SELECT bk, p1, s.trip_id, s.id, s.seat_no, 0, 650.00
  FROM trip_seats s WHERE s.trip_id = trip_c AND s.seat_no = '4A';
  INSERT INTO payments (public_id, booking_id, user_id, idempotency_key, amount, status, outcome,
                        late_callback, callback_due_at, callback_delivered_at, callback_attempts,
                        callback_next_at, resolved_at, created_at, updated_at)
  VALUES (rpad('01FXK4PAY', 26, '0'), bk, u, 'FXKDDD-1', 650.00, 'refund_required', 'success', true,
          ts + interval '11 minutes', ts + interval '11 minutes', 1, ts + interval '11 minutes',
          ts + interval '11 minutes', ts + interval '9 minutes', ts + interval '11 minutes');

  ---------------------------------------------------------------- K5
  INSERT INTO users (public_id, name, email, password_hash, role)
  VALUES (rpad('01FXK5USR', 26, '0'), 'K5 Customer', 'k5@fixture21.test', 'x', 'customer')
  RETURNING id INTO u;
  INSERT INTO holds (public_id, user_id, expires_at, status, created_at, updated_at)
  VALUES (rpad('01FXK5HLD', 26, '0'), u, ts + interval '10 minutes', 'converted', ts, ts)
  RETURNING id INTO h;
  INSERT INTO bookings (public_id, reference, user_id, hold_id, status, contact_phone, contact_email,
                        expires_at, total, cancelled_at, cancellation_reason, created_at, updated_at)
  VALUES (rpad('01FXK5BKG', 26, '0'), 'FXKEEE', u, h, 'cancelled', '0855555555', 'k5@fixture21.test',
          ts + interval '10 minutes', 650.00, ts + interval '4 minutes', 'customer', ts, ts + interval '4 minutes')
  RETURNING id INTO bk;
  INSERT INTO booking_passengers (booking_id, position, full_name, id_type, id_number)
  VALUES (bk, 1, 'Changed Mind', 'national_id', '1200200200202') RETURNING id INTO p1;
  INSERT INTO booking_items (booking_id, passenger_id, trip_id, trip_seat_id, seat_no, leg_index, price)
  SELECT bk, p1, s.trip_id, s.id, s.seat_no, 0, 650.00
  FROM trip_seats s WHERE s.trip_id = trip_c AND s.seat_no = '5A';
  INSERT INTO payments (public_id, booking_id, user_id, idempotency_key, amount, status, outcome,
                        failure_reason, callback_due_at, callback_delivered_at, callback_attempts,
                        callback_next_at, resolved_at, created_at, updated_at)
  VALUES (rpad('01FXK5PAY', 26, '0'), bk, u, 'FXKEEE-1', 650.00, 'failed', 'failure', 'card_declined',
          ts + interval '2 minutes', ts + interval '2 minutes', 1, ts + interval '2 minutes',
          ts + interval '2 minutes', ts + interval '1 minute', ts + interval '2 minutes');
END $$;
