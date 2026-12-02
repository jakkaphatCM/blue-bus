CREATE TABLE bus_seats (
  id bigserial PRIMARY KEY,
  bus_id bigint NOT NULL REFERENCES buses(id) ON DELETE CASCADE,
  seat_no text NOT NULL CHECK (seat_no ~ '^[1-9][0-9]?[A-D]$'),
  row_no smallint NOT NULL CHECK (row_no BETWEEN 1 AND 15),
  col_no smallint NOT NULL CHECK (col_no BETWEEN 0 AND 3),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT bus_seats_seat_no_key UNIQUE (bus_id, seat_no),
  CONSTRAINT bus_seats_position_key UNIQUE (bus_id, row_no, col_no)
);
