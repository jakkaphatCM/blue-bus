CREATE TABLE routes (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  origin_station_id bigint NOT NULL REFERENCES stations(id) ON DELETE RESTRICT,
  destination_station_id bigint NOT NULL REFERENCES stations(id) ON DELETE RESTRICT,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT routes_distinct_stations_check CHECK (origin_station_id <> destination_station_id),
  CONSTRAINT routes_pair_key UNIQUE (origin_station_id, destination_station_id)
);
CREATE INDEX routes_destination_station_id_idx ON routes (destination_station_id);
