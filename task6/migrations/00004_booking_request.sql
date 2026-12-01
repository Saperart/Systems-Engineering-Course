-- +goose Up
-- The receipt and the booking must be committed together. A concurrent insert
-- for the same guest and key waits for that transaction to commit or roll back.
CREATE TABLE booking_request (
    guest_id bigint NOT NULL REFERENCES guest_account (guest_id),
    request_key uuid NOT NULL,
    booking_code text NOT NULL REFERENCES booking (code)
        DEFERRABLE INITIALLY DEFERRED,

    PRIMARY KEY (guest_id, request_key),
    UNIQUE (booking_code)
);

-- +goose Down
DROP TABLE booking_request;
