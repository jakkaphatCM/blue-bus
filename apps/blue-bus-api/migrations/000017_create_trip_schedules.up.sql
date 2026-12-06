CREATE TABLE trip_schedules (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  route_id bigint NOT NULL REFERENCES routes(id) ON DELETE RESTRICT,
  bus_id bigint NOT NULL REFERENCES buses(id) ON DELETE RESTRICT,
  departure_time time NOT NULL
    CONSTRAINT trip_schedules_departure_minute_check CHECK (departure_time = date_trunc('minute', departure_time)),
  duration_minutes integer NOT NULL
    CONSTRAINT trip_schedules_duration_check CHECK (duration_minutes BETWEEN 1 AND 1439),
  weekdays smallint NOT NULL
    CONSTRAINT trip_schedules_weekdays_check CHECK (weekdays BETWEEN 1 AND 127),
  price numeric(10,2) NOT NULL
    CONSTRAINT trip_schedules_price_check CHECK (price > 0),
  active boolean NOT NULL,
  created_by bigint REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX trip_schedules_route_id_idx ON trip_schedules (route_id);
CREATE INDEX trip_schedules_active_bus_id_idx ON trip_schedules (bus_id) WHERE active;

ALTER TABLE trips
  ADD COLUMN schedule_id bigint REFERENCES trip_schedules(id) ON DELETE RESTRICT,
  ADD COLUMN service_date date,
  ADD CONSTRAINT trips_schedule_pair_check CHECK ((schedule_id IS NULL) = (service_date IS NULL)),
  ADD CONSTRAINT trips_schedule_day_key UNIQUE (schedule_id, service_date);
