ALTER TABLE users
  ADD COLUMN staff_preset text,
  ADD CONSTRAINT users_staff_preset_check
    CHECK (staff_preset IN ('checker','supervisor'));

-- Existing staff get the least-access preset before the role match is enforced.
UPDATE users SET staff_preset = 'checker' WHERE role = 'staff';

ALTER TABLE users
  ADD CONSTRAINT users_staff_preset_matches_role
    CHECK ((role = 'staff') = (staff_preset IS NOT NULL));

CREATE TABLE staff_home_stations (
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  station_id bigint NOT NULL REFERENCES stations(id) ON DELETE RESTRICT,
  assigned_by bigint REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, station_id)
);
CREATE INDEX staff_home_stations_station_id_idx ON staff_home_stations (station_id);

CREATE TABLE trip_staff_assignments (
  trip_id bigint NOT NULL REFERENCES trips(id) ON DELETE RESTRICT,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  assigned_by bigint REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (trip_id, user_id)
);
CREATE INDEX trip_staff_assignments_user_id_trip_id_idx ON trip_staff_assignments (user_id, trip_id);
