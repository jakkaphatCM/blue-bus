CREATE TABLE ticket_check_ins (
  id bigserial PRIMARY KEY,
  ticket_id bigint NOT NULL UNIQUE REFERENCES tickets(id) ON DELETE CASCADE,
  trip_id bigint NOT NULL REFERENCES trips(id),
  staff_user_id bigint NOT NULL REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED,
  method text NOT NULL CHECK (method IN ('qr','manual')),
  checked_in_at timestamptz NOT NULL
);

CREATE INDEX ticket_check_ins_trip_idx ON ticket_check_ins (trip_id, checked_in_at);
