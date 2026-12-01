-- +goose Up
CREATE TABLE web_session (
    digest bytea PRIMARY KEY,
    guest_id bigint REFERENCES guest_account,
    rep_id bigint REFERENCES hotel_rep,
    expires_at timestamptz NOT NULL,

    CHECK ((guest_id IS NULL) <> (rep_id IS NULL))
);

CREATE INDEX ix_session_expiry ON web_session (expires_at);

-- +goose Down
DROP TABLE web_session;
