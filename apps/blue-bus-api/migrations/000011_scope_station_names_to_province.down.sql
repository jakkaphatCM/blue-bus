-- Fails if two provinces share a station name; rename those stations first.
DROP INDEX stations_name_th_key;
DROP INDEX stations_name_en_key;
CREATE UNIQUE INDEX stations_name_th_key ON stations (lower(btrim(name_th)));
CREATE UNIQUE INDEX stations_name_en_key ON stations (lower(btrim(name_en))) WHERE name_en IS NOT NULL;
