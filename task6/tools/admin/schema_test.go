//go:build integration

package main

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

// Requires its own empty disposable database, never the application's volume.
func TestMigratePopulatedModel(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, dsn)
	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	defer db.Close()

	var fresh bool
	require.NoError(t, db.QueryRow(`select to_regclass('hotel') is null`).Scan(&fresh))
	require.True(t, fresh)
	require.NoError(t, goose.SetDialect("postgres"))

	const dir = "../../migrations"
	require.NoError(t, goose.UpTo(db, dir, 2))

	_, err = db.Exec(
		`INSERT INTO hotel (name, city, address, time_zone)
		 VALUES ('Inn', 'Test', 'Road', 'UTC');

		 INSERT INTO amenity (name)
		 VALUES ('Wi-Fi');

		 INSERT INTO hotel_amenity (hotel_id, amenity_id)
		 VALUES (1, 1);

		 INSERT INTO room_category (hotel_id, category_no, name, capacity)
		 VALUES (1, 7, 'Twin', 2);

		 INSERT INTO room (hotel_id, category_no, room_no)
		 VALUES (1, 7, '204');

		 INSERT INTO nightly_rate (hotel_id, category_no, night, price_rub)
		 VALUES (1, 7, current_date + 1, 19.5)`,
	)
	require.NoError(t, err)

	require.NoError(t, goose.Up(db, dir))
	for _, table := range []string{"hotel_amenity", "room_category", "nightly_rate"} {
		var n int
		require.NoError(t, db.QueryRow(
			`select count(*)
			 from pg_index i
			 join pg_attribute a
			   on a.attrelid = i.indrelid
			  and a.attnum = i.indkey[0]
			 where i.indrelid = $1::regclass
			   and i.indisprimary
			   and i.indnkeyatts = 1
			   and a.attname = $2
			   and a.attidentity = 'a'`,
			table,
			table+"_id",
		).Scan(&n))
		require.Equal(t, 1, n, table)
	}

	var n int
	require.NoError(t, db.QueryRow(
		`select count(*)
		 from room
		 join room_category using (hotel_id, category_no)
		 join nightly_rate using (hotel_id, category_no)
		 where room_no = '204'
		   and price_rub = 19.5`,
	).Scan(&n))
	require.Equal(t, 1, n)

	_, err = db.Exec(
		`insert into hotel_amenity (hotel_id, amenity_id)
		 values (1, 1)`,
	)
	require.Error(t, err)
	_, err = db.Exec(
		`insert into room (hotel_id, category_no, room_no)
		 values (1, 99, '404')`,
	)
	require.Error(t, err)

	require.NoError(t, goose.DownTo(db, dir, 2))
	require.NoError(t, goose.Up(db, dir))
}
