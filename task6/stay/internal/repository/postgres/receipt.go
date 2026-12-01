package postgres

import (
	"context"
	"database/sql"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

// A fresh key is claimed in the booking transaction. Its deferred foreign key
// is satisfied by AddBooking before commit. Failures (including price changes)
// roll back the claim along with the rest of the transaction.
func existingReceipt(
	ctx context.Context,
	tx *sql.Tx,
	i entity.Intent,
	newCode string,
) (*entity.Receipt, error) {
	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO booking_request (guest_id, request_key, booking_code)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (guest_id, request_key) DO NOTHING`,
		i.Guest,
		i.RequestKey,
		newCode,
	)
	if err != nil {
		return nil, err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 1 {
		return nil, err
	}

	// READ COMMITTED gives this next statement a fresh snapshot after a concurrent
	// claim finishes. Return the original receipt even after cancellation or sale-out.
	var receipt entity.Receipt
	var matches bool
	err = tx.QueryRowContext(
		ctx,
		`SELECT
		     b.code,
		     (b.total_rub * 100)::bigint,
		     r.hotel_id = $3
		         AND r.category_no = $4
		         AND b.arrive_on = $5::date
		         AND b.leave_on = $6::date
		         AND b.guests = $7
		         AND (b.total_rub * 100)::bigint = $8
		 FROM booking_request k
		 JOIN booking b
		   ON b.code = k.booking_code
		  AND b.guest_id = k.guest_id
		 JOIN room r ON b.room_id = r.room_id
		 WHERE k.guest_id = $1
		   AND k.request_key = $2`,
		i.Guest,
		i.RequestKey,
		i.Hotel,
		i.Category,
		i.Arrival,
		i.Departure,
		i.Party,
		i.Amount,
	).Scan(&receipt.Code, &receipt.Amount, &matches)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, entity.ErrRequestKeyReuse
	}
	return &receipt, nil
}
