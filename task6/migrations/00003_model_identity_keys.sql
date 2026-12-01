-- +goose Up
-- Keep the (hotel, category) foreign keys and business keys; add independent row IDs.
ALTER TABLE room
    DROP CONSTRAINT room_hotel_id_category_no_fkey;

ALTER TABLE nightly_rate
    DROP CONSTRAINT nightly_rate_hotel_id_category_no_fkey;

ALTER TABLE hotel_amenity
    DROP CONSTRAINT hotel_amenity_pkey,
    ADD COLUMN hotel_amenity_id bigint GENERATED ALWAYS AS IDENTITY,
    ADD PRIMARY KEY (hotel_amenity_id),
    ADD CONSTRAINT uq_hotel_amenity UNIQUE (hotel_id, amenity_id);

ALTER TABLE room_category
    DROP CONSTRAINT room_category_pkey,
    ADD COLUMN room_category_id bigint GENERATED ALWAYS AS IDENTITY,
    ADD PRIMARY KEY (room_category_id),
    ADD CONSTRAINT uq_room_category UNIQUE (hotel_id, category_no);

ALTER TABLE nightly_rate
    DROP CONSTRAINT nightly_rate_pkey,
    ADD COLUMN nightly_rate_id bigint GENERATED ALWAYS AS IDENTITY,
    ADD PRIMARY KEY (nightly_rate_id),
    ADD CONSTRAINT uq_nightly_rate UNIQUE (hotel_id, category_no, night);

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

-- +goose Down
ALTER TABLE room
    DROP CONSTRAINT room_hotel_id_category_no_fkey;

ALTER TABLE nightly_rate
    DROP CONSTRAINT nightly_rate_hotel_id_category_no_fkey;

ALTER TABLE hotel_amenity
    DROP CONSTRAINT hotel_amenity_pkey,
    DROP CONSTRAINT uq_hotel_amenity,
    DROP COLUMN hotel_amenity_id,
    ADD PRIMARY KEY (hotel_id, amenity_id);

ALTER TABLE room_category
    DROP CONSTRAINT room_category_pkey,
    DROP CONSTRAINT uq_room_category,
    DROP COLUMN room_category_id,
    ADD PRIMARY KEY (hotel_id, category_no);

ALTER TABLE nightly_rate
    DROP CONSTRAINT nightly_rate_pkey,
    DROP CONSTRAINT uq_nightly_rate,
    DROP COLUMN nightly_rate_id,
    ADD PRIMARY KEY (hotel_id, category_no, night);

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
