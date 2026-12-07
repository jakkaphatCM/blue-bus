-- A trip's seat map is replaced (a bus change on edit deletes its trip_seats
-- rows and inserts the new bus's layout). The row trigger fires on UPDATE
-- only, so open seat streams would never hear of it. This statement-level
-- trigger sends one {"tripId", "kind":"resync"} notification per trip whose
-- rows the DELETE removed; the listener turns it into a resync for that
-- trip's subscribers. A trip deleted outright (trip_seats cascade) is gone
-- from trips by then, so it sends nothing.
CREATE FUNCTION trip_seats_notify_layout() RETURNS trigger AS $$
BEGIN
  PERFORM pg_notify('trip_seat_changes', json_build_object('tripId', t.public_id, 'kind', 'resync')::text)
  FROM (SELECT DISTINCT trip_id FROM old_rows) o
  JOIN trips t ON t.id = o.trip_id;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trip_seats_layout_notify_trg
  AFTER DELETE ON trip_seats
  REFERENCING OLD TABLE AS old_rows
  FOR EACH STATEMENT
  EXECUTE FUNCTION trip_seats_notify_layout();
