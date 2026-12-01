-- +goose Up
CREATE EXTENSION btree_gist;

CREATE TABLE amenity (
    amenity_id integer GENERATED ALWAYS AS IDENTITY NOT NULL,
    name text NOT NULL,

    PRIMARY KEY (amenity_id),
    UNIQUE (name),
    CHECK (btrim(name) <> '')
);

CREATE TABLE hotel (
    hotel_id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    name text NOT NULL,
    city text NOT NULL,
    address text NOT NULL,
    time_zone text NOT NULL,
    is_published boolean DEFAULT FALSE NOT NULL,

    PRIMARY KEY (hotel_id),
    CHECK (btrim(name) <> ''),
    CHECK (btrim(city) <> ''),
    CHECK (btrim(address) <> ''),
    CHECK (btrim(time_zone) <> '')
);

CREATE TABLE hotel_amenity (
    hotel_id bigint NOT NULL,
    amenity_id integer NOT NULL,

    PRIMARY KEY (hotel_id, amenity_id)
);

CREATE TABLE hotel_rep (
    rep_id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    hotel_id bigint NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,

    PRIMARY KEY (rep_id),
    UNIQUE (email),
    CHECK (email = lower(btrim(email)) AND email <> ''),
    CHECK (btrim(password_hash) <> '')
);

CREATE TABLE guest_account (
    guest_id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    full_name text NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,

    PRIMARY KEY (guest_id),
    UNIQUE (email),
    CHECK (email = lower(btrim(email)) AND email <> ''),
    CHECK (btrim(full_name) <> ''),
    CHECK (btrim(password_hash) <> '')
);

CREATE TABLE room_category (
    hotel_id bigint NOT NULL,
    category_no smallint NOT NULL,
    name text NOT NULL,
    capacity smallint NOT NULL,

    PRIMARY KEY (hotel_id, category_no),
    UNIQUE (hotel_id, name),
    CHECK (category_no > 0),
    CHECK (capacity > 0),
    CHECK (btrim(name) <> '')
);

CREATE TABLE room (
    room_id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    hotel_id bigint NOT NULL,
    category_no smallint NOT NULL,
    room_no text NOT NULL,

    PRIMARY KEY (room_id),
    UNIQUE (hotel_id, room_no),
    CHECK (btrim(room_no) <> '')
);

CREATE TABLE nightly_rate (
    hotel_id bigint NOT NULL,
    category_no smallint NOT NULL,
    night date NOT NULL,
    price_rub numeric(12, 2) NOT NULL,

    PRIMARY KEY (hotel_id, category_no, night),
    CHECK (price_rub > 0 AND price_rub <> 'NaN'::numeric)
);

CREATE TABLE booking (
    booking_id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    code text NOT NULL,
    guest_id bigint NOT NULL,
    room_id bigint NOT NULL,
    arrive_on date NOT NULL,
    leave_on date NOT NULL,
    guests smallint NOT NULL,
    total_rub numeric(12, 2) NOT NULL,
    status text DEFAULT 'confirmed' NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,
    cancelled_at timestamptz,

    PRIMARY KEY (booking_id),
    UNIQUE (code),
    CHECK (leave_on > arrive_on),
    CHECK (guests > 0),
    CHECK (total_rub > 0 AND total_rub <> 'NaN'::numeric),
    CHECK (
        (status = 'confirmed' AND cancelled_at IS NULL)
        OR (
            status = 'cancelled'
            AND cancelled_at IS NOT NULL
            AND cancelled_at >= created_at
        )
    ),
    CHECK (btrim(code) <> '')
);

ALTER TABLE hotel_amenity
    ADD FOREIGN KEY (amenity_id)
        REFERENCES amenity (amenity_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE hotel_amenity
    ADD FOREIGN KEY (hotel_id)
        REFERENCES hotel (hotel_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE hotel_rep
    ADD FOREIGN KEY (hotel_id)
        REFERENCES hotel (hotel_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE room_category
    ADD FOREIGN KEY (hotel_id)
        REFERENCES hotel (hotel_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE room
    ADD FOREIGN KEY (hotel_id, category_no)
        REFERENCES room_category (hotel_id, category_no)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE nightly_rate
    ADD FOREIGN KEY (hotel_id, category_no)
        REFERENCES room_category (hotel_id, category_no)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE booking
    ADD FOREIGN KEY (guest_id)
        REFERENCES guest_account (guest_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE booking
    ADD FOREIGN KEY (room_id)
        REFERENCES room (room_id)
        ON DELETE RESTRICT
        ON UPDATE RESTRICT;

ALTER TABLE booking
    ADD CONSTRAINT ex_booking_overlap
    EXCLUDE USING gist (
        room_id WITH =,
        daterange(arrive_on, leave_on, '[)') WITH &&
    ) WHERE (status = 'confirmed');

CREATE INDEX ix_hotel_city ON hotel (lower(city))
    WHERE is_published;

CREATE INDEX ix_amenity_hotels ON hotel_amenity (amenity_id, hotel_id);

CREATE INDEX ix_rep_hotel ON hotel_rep (hotel_id);

CREATE INDEX ix_room_category ON room (hotel_id, category_no);

CREATE INDEX ix_guest_history ON booking (guest_id, created_at DESC);

CREATE INDEX ix_room_calendar ON booking (room_id, arrive_on);

-- +goose StatementBegin
CREATE FUNCTION check_hotel_zone()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_timezone_names
        WHERE name = NEW.time_zone
    ) THEN
        RAISE EXCEPTION 'unknown hotel time zone' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END
$$;

CREATE TRIGGER tr_hotel_zone
    BEFORE INSERT OR UPDATE OF time_zone ON hotel
    FOR EACH ROW
    EXECUTE FUNCTION check_hotel_zone();

CREATE FUNCTION guard_booking()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    zone_name text;
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'booking history cannot be deleted' USING ERRCODE = '23514';
    END IF;

    IF OLD.status <> 'confirmed'
       OR NEW.status <> 'cancelled'
       OR (to_jsonb(NEW) - 'status' - 'cancelled_at')
          IS DISTINCT FROM (to_jsonb(OLD) - 'status' - 'cancelled_at') THEN
        RAISE EXCEPTION 'only cancellation is allowed' USING ERRCODE = '23514';
    END IF;

    SELECT h.time_zone INTO STRICT zone_name
    FROM room r
    JOIN hotel h USING (hotel_id)
    WHERE r.room_id = OLD.room_id;

    IF (statement_timestamp() AT TIME ZONE zone_name)::date >= OLD.arrive_on THEN
        RAISE EXCEPTION 'too late to cancel' USING ERRCODE = '23514';
    END IF;

    NEW.cancelled_at = statement_timestamp();
    RETURN NEW;
END
$$;

CREATE TRIGGER tr_booking_guard
    BEFORE UPDATE OR DELETE ON booking
    FOR EACH ROW
    EXECUTE FUNCTION guard_booking();
-- +goose StatementEnd

-- +goose Down
DROP TABLE
    booking,
    nightly_rate,
    room,
    room_category,
    hotel_rep,
    hotel_amenity,
    guest_account,
    amenity,
    hotel;

DROP FUNCTION guard_booking(), check_hotel_zone();
