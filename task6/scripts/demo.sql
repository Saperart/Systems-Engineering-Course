-- Run once on a local stand using: docker compose exec -T db psql -U keys -d keys -v ON_ERROR_STOP=1 < scripts/demo.sql
-- No accounts or passwords. Does not update existing hotels or reservations.
BEGIN;

DO $$
DECLARE
    hid bigint;
    aid integer;
    today date := (now() AT TIME ZONE 'Europe/Moscow')::date;
BEGIN
    IF EXISTS (
        SELECT 1
        FROM hotel
        WHERE name = 'Тихий двор'
          AND city = 'Казань'
          AND address = 'Демонстрационная улица, 7'
    ) THEN
        RAISE NOTICE 'Example hotel already exists; existing data is unchanged';
        RETURN;
    END IF;

    INSERT INTO hotel (name, city, address, time_zone, is_published)
    VALUES ('Тихий двор', 'Казань', 'Демонстрационная улица, 7', 'Europe/Moscow', TRUE)
    RETURNING hotel_id INTO hid;

    INSERT INTO amenity (name)
    VALUES ('Wi-Fi')
    ON CONFLICT (name) DO UPDATE
        SET name = EXCLUDED.name
    RETURNING amenity_id INTO aid;

    INSERT INTO hotel_amenity (hotel_id, amenity_id)
    VALUES (hid, aid);

    INSERT INTO room_category (hotel_id, category_no, name, capacity)
    VALUES (hid, 1, 'Стандарт', 2);

    INSERT INTO room (hotel_id, category_no, room_no)
    VALUES (hid, 1, '204');

    INSERT INTO nightly_rate (hotel_id, category_no, night, price_rub)
    VALUES
        (hid, 1, today + 11, 4800),
        (hid, 1, today + 12, 5200);
END
$$;

COMMIT;

SELECT
    min(night) - 1 AS requested_arrival,
    min(night) + 1 AS requested_departure,
    min(night) AS available_arrival,
    max(night) + 1 AS available_departure
FROM nightly_rate n
JOIN hotel h USING (hotel_id)
WHERE h.name = 'Тихий двор'
  AND h.city = 'Казань'
  AND h.address = 'Демонстрационная улица, 7';
