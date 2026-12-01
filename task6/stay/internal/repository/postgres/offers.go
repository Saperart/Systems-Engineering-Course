package postgres

import (
	"context"
	"encoding/json"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

// Search and the locked confirmation share the same room and nightly-price rules.
// A rate for every night and one physical room for the entire interval are required.
const available = `WITH requested AS (
    SELECT
        $1::date AS arrival,
        $2::date AS departure,
        $3::smallint AS party,
        $4::int AS flex
), dates AS (
    SELECT arrival + shift AS a, departure + shift AS b, party
    FROM requested
    CROSS JOIN LATERAL generate_series(-flex, flex) AS shift
)
SELECT
    h.hotel_id,
    h.name,
    c.category_no,
    c.name,
    d.a::text,
    d.b::text,
    quote.amount,
    quote.nights,
    free.room_id
FROM dates d
JOIN hotel h
  ON h.is_published
 AND d.a >= (statement_timestamp() AT TIME ZONE h.time_zone)::date
JOIN room_category c
  ON c.hotel_id = h.hotel_id
 AND c.capacity >= d.party
CROSS JOIN LATERAL (
    SELECT
        (sum(n.price_rub) * 100)::bigint AS amount,
        json_agg(
            json_build_object('date', n.night, 'amount', (n.price_rub * 100)::bigint)
            ORDER BY n.night
        ) AS nights
    FROM nightly_rate n
    WHERE n.hotel_id = h.hotel_id
      AND n.category_no = c.category_no
      AND n.night >= d.a
      AND n.night < d.b
    HAVING count(*) = d.b - d.a
) quote
CROSS JOIN LATERAL (
    SELECT r.room_id
    FROM room r
    WHERE r.hotel_id = c.hotel_id
      AND r.category_no = c.category_no
      AND NOT EXISTS (
          SELECT 1
          FROM booking b
          WHERE b.room_id = r.room_id
            AND b.status = 'confirmed'
            AND daterange(b.arrive_on, b.leave_on, '[)') && daterange(d.a, d.b, '[)')
      )
    ORDER BY r.room_id
    LIMIT 1
) free `

const searchFilter = `WHERE lower(h.city) = lower($5)
  AND ($6::bigint IS NULL OR quote.amount <= $6)
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($7::text[]) want
      WHERE NOT EXISTS (
          SELECT 1
          FROM hotel_amenity ha
          JOIN amenity am USING (amenity_id)
          WHERE ha.hotel_id = h.hotel_id
            AND lower(am.name) = lower(want)
      )
  )
ORDER BY d.a, quote.amount, h.hotel_id, c.category_no`

type scanRow interface {
	Scan(...any) error
}

type candidate struct {
	entity.Offer
	room int64
}

func scanCandidate(row scanRow) (candidate, error) {
	var c candidate
	var nights []byte
	err := row.Scan(
		&c.Hotel,
		&c.Name,
		&c.Category,
		&c.Label,
		&c.Arrival,
		&c.Departure,
		&c.Amount,
		&nights,
		&c.room,
	)
	if err != nil {
		return candidate{}, err
	}
	err = json.Unmarshal(nights, &c.Nights)
	return c, err
}

func (r *Repository) Search(ctx context.Context, s entity.Search) ([]entity.Offer, error) {
	shift := 0
	if s.Flexible {
		shift = 1
	}
	rows, err := r.db.QueryContext(
		ctx,
		available+searchFilter,
		s.Arrival,
		s.Departure,
		s.Party,
		shift,
		s.City,
		s.Budget,
		s.Amenities,
	)
	if err != nil {
		return nil, dataError(err)
	}
	defer rows.Close()
	offers := []entity.Offer{}
	for rows.Next() {
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, dataError(err)
		}
		offers = append(offers, c.Offer)
	}
	return offers, dataError(rows.Err())
}
