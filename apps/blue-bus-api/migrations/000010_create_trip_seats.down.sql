DROP TRIGGER IF EXISTS trip_seats_notify_trg ON trip_seats;
DROP TRIGGER IF EXISTS trip_seats_version_trg ON trip_seats;
DROP FUNCTION IF EXISTS trip_seats_notify();
DROP FUNCTION IF EXISTS trip_seats_bump_version();
DROP TABLE IF EXISTS trip_seats;
