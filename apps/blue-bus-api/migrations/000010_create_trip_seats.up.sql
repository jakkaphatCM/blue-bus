CREATE TABLE trip_seats (
  id bigserial PRIMARY KEY,
  trip_id bigint NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
  bus_seat_id bigint NOT NULL,
  seat_no text NOT NULL CHECK (seat_no ~ '^[1-9][0-9]?[A-D]$'),
  row_no smallint NOT NULL CHECK (row_no BETWEEN 1 AND 15),
  col_no smallint NOT NULL CHECK (col_no BETWEEN 0 AND 3),
  status text NOT NULL DEFAULT 'available',
  hold_id bigint REFERENCES holds(id) ON DELETE SET NULL,
  held_until timestamptz,
  version bigint NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT trip_seats_bus_seat_fk FOREIGN KEY (bus_seat_id) REFERENCES bus_seats(id) ON DELETE RESTRICT,
  CONSTRAINT trip_seats_status_check CHECK (status IN ('available','blocked','booked')),
  CONSTRAINT trip_seats_seat_key UNIQUE (trip_id, seat_no),
  CONSTRAINT trip_seats_lock_order_key UNIQUE (trip_id, bus_seat_id),
  CONSTRAINT trip_seats_hold_pair_check CHECK ((hold_id IS NULL) = (held_until IS NULL))
);

CREATE INDEX trip_seats_hold_idx ON trip_seats (hold_id) WHERE hold_id IS NOT NULL;

INSERT INTO trip_seats (trip_id, bus_seat_id, seat_no, row_no, col_no)
SELECT t.id, s.id, s.seat_no, s.row_no, s.col_no
FROM trips t JOIN bus_seats s ON s.bus_id = t.bus_id;

CREATE FUNCTION trip_seats_bump_version() RETURNS trigger AS $$
BEGIN
  NEW.version := OLD.version + 1;
  NEW.updated_at := now();
  -- ON DELETE SET NULL on hold_id must also clear the paired deadline.
  IF NEW.hold_id IS NULL THEN
    NEW.held_until := NULL;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trip_seats_version_trg
  BEFORE UPDATE ON trip_seats
  FOR EACH ROW EXECUTE FUNCTION trip_seats_bump_version();

CREATE FUNCTION trip_seats_notify() RETURNS trigger AS $$
BEGIN
  PERFORM pg_notify('trip_seat_changes', json_build_object(
    'tripId', (SELECT public_id FROM trips WHERE id = NEW.trip_id),
    'seatNo', NEW.seat_no,
    'status', CASE WHEN NEW.status = 'available' AND NEW.hold_id IS NOT NULL THEN 'held' ELSE NEW.status END,
    'version', NEW.version)::text);
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trip_seats_notify_trg
  AFTER UPDATE ON trip_seats
  FOR EACH ROW
  WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.hold_id IS DISTINCT FROM NEW.hold_id)
  EXECUTE FUNCTION trip_seats_notify();
