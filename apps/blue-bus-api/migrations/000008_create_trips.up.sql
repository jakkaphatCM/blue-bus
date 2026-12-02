CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE trips (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  route_id bigint NOT NULL REFERENCES routes(id) ON DELETE RESTRICT,
  bus_id bigint NOT NULL REFERENCES buses(id) ON DELETE RESTRICT,
  departure_at timestamptz NOT NULL,
  arrival_at timestamptz NOT NULL,
  price numeric(10,2) NOT NULL CONSTRAINT trips_price_check CHECK (price > 0),
  status text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled','departed','completed','cancelled')),
  booking_open boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT trips_arrival_after_departure_check CHECK (arrival_at > departure_at),
  CONSTRAINT trips_bus_no_overlap EXCLUDE USING gist
    (bus_id WITH =, tstzrange(departure_at, arrival_at, '[)') WITH &&)
    WHERE (status <> 'cancelled')
);

CREATE INDEX trips_route_departure_idx ON trips (route_id, departure_at);
