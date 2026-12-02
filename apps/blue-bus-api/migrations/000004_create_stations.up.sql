CREATE TABLE stations (
  id bigserial PRIMARY KEY,
  public_id char(26) NOT NULL UNIQUE,
  name_th text NOT NULL CONSTRAINT stations_name_th_check CHECK (char_length(btrim(name_th)) BETWEEN 1 AND 100),
  name_en text CONSTRAINT stations_name_en_check CHECK (name_en IS NULL OR char_length(btrim(name_en)) BETWEEN 1 AND 100),
  province text NOT NULL CHECK (char_length(btrim(province)) BETWEEN 1 AND 100),
  address text NOT NULL CHECK (char_length(btrim(address)) BETWEEN 1 AND 500),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX stations_name_th_key ON stations (lower(btrim(name_th)));
CREATE UNIQUE INDEX stations_name_en_key ON stations (lower(btrim(name_en))) WHERE name_en IS NOT NULL;
