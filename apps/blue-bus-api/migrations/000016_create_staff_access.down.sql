DROP TABLE trip_staff_assignments;
DROP TABLE staff_home_stations;

ALTER TABLE users
  DROP CONSTRAINT users_staff_preset_matches_role,
  DROP CONSTRAINT users_staff_preset_check,
  DROP COLUMN staff_preset;
