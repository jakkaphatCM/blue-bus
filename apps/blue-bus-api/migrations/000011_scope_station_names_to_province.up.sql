-- Station names no longer repeat the city ("บขส. 2" exists in several
-- provinces), so a name is unique within its province, not globally.
-- The index names stay the same so ErrStationNameTaken still maps them.
DROP INDEX stations_name_th_key;
DROP INDEX stations_name_en_key;
CREATE UNIQUE INDEX stations_name_th_key ON stations (lower(btrim(province)), lower(btrim(name_th)));
CREATE UNIQUE INDEX stations_name_en_key ON stations (lower(btrim(province)), lower(btrim(name_en))) WHERE name_en IS NOT NULL;
