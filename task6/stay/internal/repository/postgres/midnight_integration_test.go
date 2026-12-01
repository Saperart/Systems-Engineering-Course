//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

// Model a transaction started before Moscow midnight whose post-lock availability
// statement starts after it. Override only the two clocks on this transaction's
// search_path: no OS clock changes, sleeps or edits to production functions.
func TestAvailabilityUsesPostLockLocalDate(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, dsn, "requires a disposable migrated database")
	ctx := context.Background()
	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()

	_, err = tx.ExecContext(
		ctx,
		`CREATE SCHEMA test_midnight_clocks;

		 CREATE FUNCTION test_midnight_clocks.now()
		     RETURNS timestamptz
		     LANGUAGE sql STABLE
		     AS $$ SELECT timestamptz '2032-04-10 20:59:59+00' $$;

		 CREATE FUNCTION test_midnight_clocks.statement_timestamp()
		     RETURNS timestamptz
		     LANGUAGE sql STABLE
		     AS $$ SELECT timestamptz '2032-04-10 21:00:01+00' $$;

		 SET LOCAL search_path TO test_midnight_clocks, pg_catalog, public;`,
	)
	require.NoError(t, err)

	var id int64
	require.NoError(t, tx.QueryRowContext(
		ctx,
		`INSERT INTO hotel (name, city, address, time_zone, is_published)
		 VALUES ('Midnight', 'Test', 'Road', 'Europe/Moscow', true)
		 RETURNING hotel_id`,
	).Scan(&id))
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO room_category (hotel_id, category_no, name, capacity)
		 VALUES ($1, 1, 'Twin', 2)`,
		id,
	)
	require.NoError(t, err)
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO room (hotel_id, category_no, room_no)
		 VALUES ($1, 1, '101')`,
		id,
	)
	require.NoError(t, err)
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO nightly_rate (hotel_id, category_no, night, price_rub)
		 VALUES
		     ($1, 1, '2032-04-10', 2000),
		     ($1, 1, '2032-04-11', 2000)`,
		id,
	)
	require.NoError(t, err)

	var start, check string
	require.NoError(t, tx.QueryRowContext(
		ctx,
		`SELECT
		     (now() AT TIME ZONE time_zone)::date::text,
		     (statement_timestamp() AT TIME ZONE time_zone)::date::text
		 FROM hotel
		 WHERE hotel_id = $1
		 FOR UPDATE`,
		id,
	).Scan(&start, &check))
	require.Equal(t, "2032-04-10", start)
	require.Equal(t, "2032-04-11", check)

	query := available + `WHERE h.hotel_id = $5 AND c.category_no = $6`
	_, err = scanCandidate(tx.QueryRowContext(
		ctx,
		query,
		"2032-04-10",
		"2032-04-11",
		2,
		0,
		id,
		1,
	))
	require.ErrorIs(
		t,
		err,
		sql.ErrNoRows,
		"the old local arrival date expired before eligibility was checked",
	)

	c, err := scanCandidate(tx.QueryRowContext(
		ctx,
		query,
		"2032-04-11",
		"2032-04-12",
		2,
		0,
		id,
		1,
	))
	require.NoError(t, err)
	require.Equal(t, int64(200000), c.Amount)
}
