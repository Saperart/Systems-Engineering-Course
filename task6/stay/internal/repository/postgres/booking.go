package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/db"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

func rub(kopecks int64) string {
	return fmt.Sprintf("%d.%02d", kopecks/100, kopecks%100)
}

func reservationError(err error) error {
	if errors.Is(err, sql.ErrNoRows) || sqlState(err, "23P01") {
		return entity.ErrFull
	}
	return dataError(err)
}

func (r *Repository) Reserve(ctx context.Context, i entity.Intent) (entity.Receipt, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return entity.Receipt{}, err
	}
	defer tx.Rollback()

	var nonce [12]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return entity.Receipt{}, err
	}
	newCode := "K-" + hex.EncodeToString(nonce[:])
	if i.RequestKey != "" {
		receipt, err := existingReceipt(ctx, tx, i, newCode)
		if err != nil {
			return entity.Receipt{}, err
		}
		if receipt != nil {
			return *receipt, nil
		}
	}

	q := store.New(tx)
	// Inventory changes and competing reservations use the same hotel lock. Re-read
	// availability in a separate statement after acquiring it (READ COMMITTED).
	if _, err = q.LockHotel(ctx, i.Hotel); err != nil {
		return entity.Receipt{}, reservationError(err)
	}
	c, err := scanCandidate(tx.QueryRowContext(
		ctx,
		available+`WHERE h.hotel_id = $5 AND c.category_no = $6`,
		i.Arrival,
		i.Departure,
		i.Party,
		0,
		i.Hotel,
		i.Category,
	))
	if err != nil {
		return entity.Receipt{}, reservationError(err)
	}
	if c.Amount != i.Amount {
		return entity.Receipt{
			Amount: c.Amount,
			Nights: c.Nights,
		}, entity.ErrPrice
	}

	from, err := time.Parse(time.DateOnly, i.Arrival)
	if err != nil {
		return entity.Receipt{}, entity.ErrInput
	}
	to, err := time.Parse(time.DateOnly, i.Departure)
	if err != nil {
		return entity.Receipt{}, entity.ErrInput
	}

	code, err := q.AddBooking(ctx, store.AddBookingParams{
		Code:     newCode,
		GuestID:  i.Guest,
		RoomID:   c.room,
		ArriveOn: from,
		LeaveOn:  to,
		Guests:   i.Party,
		TotalRub: rub(c.Amount),
	})
	if err != nil {
		return entity.Receipt{}, reservationError(err)
	}
	if err = tx.Commit(); err != nil {
		return entity.Receipt{}, reservationError(err)
	}
	return entity.Receipt{
		Code:   code,
		Amount: c.Amount,
	}, nil
}

func (r *Repository) Cancel(ctx context.Context, id int64, code string) error {
	n, err := store.New(r.db).CancelBooking(ctx, store.CancelBookingParams{
		Code:    code,
		GuestID: id,
	})
	if sqlState(err, "23514") {
		return entity.ErrAccess
	}
	if err != nil {
		return dataError(err)
	}
	if n != 1 {
		return entity.ErrAccess
	}
	return nil
}
