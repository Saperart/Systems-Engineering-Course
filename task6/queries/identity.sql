-- name: CreateGuest :one
INSERT INTO guest_account (full_name, email, password_hash)
VALUES ($1, $2, $3)
RETURNING guest_id;

-- name: GuestLogin :one
SELECT guest_id, full_name, password_hash
FROM guest_account
WHERE email = $1;

-- name: RepLogin :one
SELECT rep_id, hotel_id, password_hash
FROM hotel_rep
WHERE email = $1;

-- name: SaveSession :exec
INSERT INTO web_session (digest, guest_id, rep_id, expires_at)
VALUES ($1, $2, $3, now() + INTERVAL '12 hours');

-- name: LookupSession :one
SELECT
    COALESCE(g.guest_id, r.rep_id, 0)::bigint AS account_id,
    COALESCE(r.hotel_id, 0)::bigint AS hotel_id,
    COALESCE(g.full_name, r.email, '')::text AS name
FROM web_session s
LEFT JOIN guest_account g ON s.guest_id = g.guest_id
LEFT JOIN hotel_rep r ON s.rep_id = r.rep_id
WHERE s.digest = $1
  AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM web_session
WHERE digest = $1;
