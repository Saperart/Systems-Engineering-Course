package postgres

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

const bookingRows = `SELECT
    b.code,
    h.name,
    c.name,
    b.arrive_on::text,
    b.leave_on::text,
    b.guests,
    b.total_rub::text,
    b.status,
    r.room_no,
    g.full_name
FROM booking b
JOIN guest_account g USING (guest_id)
JOIN room r USING (room_id)
JOIN hotel h USING (hotel_id)
JOIN room_category c USING (hotel_id, category_no) `

func (r *Repository) History(ctx context.Context, id int64) ([]entity.Booking, error) {
	return r.bookings(ctx, `WHERE b.guest_id = $1`, id)
}

func (r *Repository) Calendar(ctx context.Context, id int64) ([]entity.Booking, error) {
	return r.bookings(ctx, `WHERE h.hotel_id = $1`, id)
}

func (r *Repository) bookings(ctx context.Context, filter string, id int64) ([]entity.Booking, error) {
	rows, err := r.db.QueryContext(
		ctx,
		bookingRows+filter+` ORDER BY b.created_at DESC, b.booking_id DESC`,
		id,
	)
	if err != nil {
		return nil, dataError(err)
	}
	defer rows.Close()
	out := []entity.Booking{}
	for rows.Next() {
		var b entity.Booking
		if err := rows.Scan(
			&b.Code,
			&b.Hotel,
			&b.Category,
			&b.Arrival,
			&b.Departure,
			&b.Party,
			&b.AmountRub,
			&b.Status,
			&b.Room,
			&b.Guest,
		); err != nil {
			return nil, dataError(err)
		}
		out = append(out, b)
	}
	return out, dataError(rows.Err())
}
