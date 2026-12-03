CREATE TABLE bookings (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  reference char(6) NOT NULL UNIQUE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  hold_id bigint NOT NULL UNIQUE REFERENCES holds(id) ON DELETE CASCADE,
  status text NOT NULL,
  contact_phone text NOT NULL,
  contact_email text NOT NULL,
  expires_at timestamptz NOT NULL,
  total numeric(10,2) NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT bookings_status_check CHECK (status IN ('pending_payment','confirmed','expired','cancelled','completed'))
);

CREATE UNIQUE INDEX bookings_one_pending_per_user ON bookings (user_id) WHERE status = 'pending_payment';
CREATE INDEX bookings_pending_expires_idx ON bookings (expires_at) WHERE status = 'pending_payment';

CREATE TABLE booking_passengers (
  id bigserial PRIMARY KEY,
  booking_id bigint NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  position smallint NOT NULL CHECK (position BETWEEN 1 AND 6),
  full_name text NOT NULL,
  id_type text NOT NULL CHECK (id_type IN ('national_id','passport')),
  id_number text NOT NULL,
  UNIQUE (booking_id, position)
);

CREATE TABLE booking_items (
  id bigserial PRIMARY KEY,
  booking_id bigint NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  passenger_id bigint NOT NULL REFERENCES booking_passengers(id) ON DELETE CASCADE,
  trip_id bigint NOT NULL REFERENCES trips(id),
  trip_seat_id bigint NOT NULL REFERENCES trip_seats(id),
  seat_no text NOT NULL,
  leg_index smallint NOT NULL CHECK (leg_index BETWEEN 0 AND 1),
  price numeric(10,2) NOT NULL,
  UNIQUE (booking_id, trip_id, seat_no),
  UNIQUE (passenger_id, leg_index)
);
