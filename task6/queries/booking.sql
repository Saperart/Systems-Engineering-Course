-- name: LockHotel :one
SELECT hotel_id
FROM hotel
WHERE hotel_id = $1
  AND is_published
FOR UPDATE;

-- name: AddBooking :one
INSERT INTO booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING code;

-- name: CancelBooking :execrows
UPDATE booking
SET status = 'cancelled'
WHERE code = $1
  AND guest_id = $2
  AND status = 'confirmed';
