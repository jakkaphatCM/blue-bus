ALTER TABLE trips
  DROP CONSTRAINT trips_schedule_day_key,
  DROP CONSTRAINT trips_schedule_pair_check,
  DROP COLUMN service_date,
  DROP COLUMN schedule_id;

DROP TABLE trip_schedules;
