package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

// Explicit projections preserve the inventory contract even if the storage schema adds keys.
const inventory = `SELECT
    h.name,
    h.city,
    h.address,
    h.time_zone,
    h.is_published,
    (
        SELECT json_agg(a.name ORDER BY a.name)
        FROM hotel_amenity ha
        JOIN amenity a USING (amenity_id)
        WHERE ha.hotel_id = h.hotel_id
    ),
    (
        SELECT json_agg(c ORDER BY c.category_no)
        FROM (
            SELECT hotel_id, category_no, name, capacity
            FROM room_category
            WHERE hotel_id = h.hotel_id
        ) c
    ),
    (
        SELECT json_agg(r ORDER BY r.room_id)
        FROM (
            SELECT room_id, hotel_id, category_no, room_no
            FROM room
            WHERE hotel_id = h.hotel_id
        ) r
    ),
    (
        SELECT json_agg(n ORDER BY n.night, n.category_no)
        FROM (
            SELECT hotel_id, category_no, night, price_rub
            FROM nightly_rate
            WHERE hotel_id = h.hotel_id
        ) n
    )
FROM hotel h
WHERE h.hotel_id = $1`

func (r *Repository) Inventory(ctx context.Context, id int64) ([]entity.Inventory, error) {
	var i entity.Inventory
	var amenities, categories, rooms, rates []byte
	err := r.db.QueryRowContext(ctx, inventory, id).Scan(
		&i.Name,
		&i.City,
		&i.Address,
		&i.Zone,
		&i.Published,
		&amenities,
		&categories,
		&rooms,
		&rates,
	)
	if err == sql.ErrNoRows {
		return []entity.Inventory{}, nil
	}
	if err != nil {
		return nil, dataError(err)
	}

	for _, col := range []struct {
		raw  []byte
		dest any
	}{
		{amenities, &i.Amenities},
		{categories, &i.Categories},
		{rooms, &i.Rooms},
		{rates, &i.Rates},
	} {
		if col.raw != nil {
			if err = json.Unmarshal(col.raw, col.dest); err != nil {
				return nil, err
			}
		}
	}
	return []entity.Inventory{i}, nil
}

func (r *Repository) Edit(ctx context.Context, id int64, e entity.Edit) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var locked int64
	if err = tx.QueryRowContext(
		ctx,
		`SELECT hotel_id
		 FROM hotel
		 WHERE hotel_id = $1
		 FOR UPDATE`,
		id,
	).Scan(&locked); err != nil {
		return dataError(err)
	}

	switch e.Kind {
	case "hotel":
		err = editHotel(ctx, tx, id, e)
	case "category":
		err = editCategory(ctx, tx, id, e)
	case "room":
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO room (hotel_id, category_no, room_no)
			 VALUES ($1, $2, $3)`,
			id,
			e.Category,
			e.Room,
		)
	case "rate":
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO nightly_rate (hotel_id, category_no, night, price_rub)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (hotel_id, category_no, night) DO UPDATE
			 SET price_rub = excluded.price_rub`,
			id,
			e.Category,
			e.Night,
			rub(e.Amount),
		)
	default:
		return entity.ErrInput
	}
	if err != nil {
		return dataError(err)
	}
	return dataError(tx.Commit())
}

func editCategory(ctx context.Context, tx *sql.Tx, id int64, e entity.Edit) error {
	// This statement sees reservations committed while Edit waited for the hotel lock.
	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO room_category (hotel_id, category_no, name, capacity)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (hotel_id, category_no) DO UPDATE
		 SET name = excluded.name,
		     capacity = excluded.capacity
		 WHERE NOT EXISTS (
		     SELECT FROM room r
		     JOIN hotel h USING (hotel_id)
		     JOIN booking b USING (room_id)
		     WHERE r.hotel_id = excluded.hotel_id
		       AND r.category_no = excluded.category_no
		       AND b.status = 'confirmed'
		       AND b.guests > excluded.capacity
		       AND b.leave_on > (statement_timestamp() AT TIME ZONE h.time_zone)::date
		 )`,
		id,
		e.Category,
		e.Name,
		e.Capacity,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return entity.ErrCapacityConflict
	}
	return nil
}

func editHotel(ctx context.Context, tx *sql.Tx, id int64, e entity.Edit) error {
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE hotel
		 SET name = $2,
		     city = $3,
		     address = $4,
		     time_zone = $5,
		     is_published = $6
		 WHERE hotel_id = $1`,
		id,
		e.Name,
		e.City,
		e.Address,
		e.Zone,
		e.Published,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM hotel_amenity
		 WHERE hotel_id = $1`,
		id,
	); err != nil {
		return err
	}

	for _, a := range e.Amenities {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if _, err := tx.ExecContext(
			ctx,
			`WITH item AS (
			     INSERT INTO amenity (name)
			     VALUES ($2)
			     ON CONFLICT (name) DO UPDATE
			     SET name = excluded.name
			     RETURNING amenity_id
			 )
			 INSERT INTO hotel_amenity (hotel_id, amenity_id)
			 SELECT $1, amenity_id
			 FROM item
			 ON CONFLICT (hotel_id, amenity_id) DO NOTHING`,
			id,
			a,
		); err != nil {
			return err
		}
	}
	return nil
}
