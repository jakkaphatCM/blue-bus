CREATE TABLE buses (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  plate_number text NOT NULL
    CONSTRAINT buses_plate_number_normalized_check
    CHECK (plate_number = regexp_replace(btrim(plate_number), '\s+', ' ', 'g') AND char_length(plate_number) BETWEEN 1 AND 50),
  bus_type text NOT NULL CHECK (bus_type IN ('standard','vip')),
  layout_template text NOT NULL CHECK (layout_template IN ('2-2','2-1')),
  row_count int NOT NULL CHECK (row_count BETWEEN 1 AND 15),
  capacity int NOT NULL CHECK (capacity > 0),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT buses_plate_number_key UNIQUE (plate_number)
);
