//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/repository/postgres"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/booking"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/catalog"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

type fixtureUser struct {
	entity.Principal
}

func (u fixtureUser) Resolve(context.Context, string) (entity.Principal, error) {
	return u.Principal, nil
}

func TestAcceptance(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, dsn, "give an EMPTY disposable database")
	ctx := context.Background()
	db, e := sql.Open("pgx", dsn)
	require.NoError(t, e)
	defer db.Close()

	var fresh bool
	require.NoError(t, db.QueryRow("select to_regclass('booking') is null").Scan(&fresh))
	require.True(t, fresh, "refusing nonempty database")
	require.NoError(t, goose.SetDialect("postgres"))
	require.NoError(t, goose.Up(db, "../../migrations"))

	r := postgres.New(db)
	writer := booking.New(r)
	finder := catalog.NewSearch(r)

	var h, g1, g2 int64
	require.NoError(t, db.QueryRow(
		`INSERT INTO hotel (name, city, address, time_zone, is_published)
		 VALUES ('Тихий двор', 'Казань', 'Центр', 'Europe/Moscow', true)
		 RETURNING hotel_id`,
	).Scan(&h))
	for j, p := range []*int64{&g1, &g2} {
		require.NoError(t, db.QueryRow(
			`INSERT INTO guest_account (full_name, email, password_hash)
			 VALUES ('Гость', $1, 'fixture')
			 RETURNING guest_id`,
			[]string{"a@example.test", "b@example.test"}[j],
		).Scan(p))
	}

	guests := map[int64]session.GuestScope{}
	for _, id := range []int64{g1, g2} {
		scope, err := session.NewAccess(fixtureUser{
			entity.Principal{
				Role:      "guest",
				AccountID: id,
			},
		}).Guest(ctx, "test")
		require.NoError(t, err)
		guests[id] = scope
	}
	rep, e := session.NewAccess(fixtureUser{
		entity.Principal{
			Role:      "rep",
			AccountID: 1,
			HotelID:   h,
		},
	}).Hotel(ctx, "test")
	require.NoError(t, e)

	hotel := catalog.NewHotel(r)
	edit := func(v entity.Edit) {
		t.Helper()
		require.NoError(t, hotel.Edit(ctx, rep, v))
	}
	edit(entity.Edit{
		Kind:      "hotel",
		Name:      "Тихий двор",
		City:      "Казань",
		Address:   "Центр",
		Zone:      "Europe/Moscow",
		Published: true,
		Amenities: []string{"Wi-Fi"},
	})
	edit(entity.Edit{
		Kind:     "category",
		Category: 1,
		Name:     "Двухместный",
		Capacity: 2,
	})
	edit(entity.Edit{
		Kind:     "room",
		Category: 1,
		Room:     "204",
	})

	d := time.Now().UTC().AddDate(0, 0, 45)
	day := func(n int) string {
		return d.AddDate(0, 0, n).Format(time.DateOnly)
	}
	for j, p := range []int64{480000, 520000, 300000} {
		edit(entity.Edit{
			Kind:     "rate",
			Category: 1,
			Night:    day(j + 1),
			Amount:   p,
		})
	}

	s := entity.Search{
		City:      "Казань",
		Arrival:   day(0),
		Departure: day(2),
		Party:     2,
		Amenities: []string{"Wi-Fi"},
	}
	os_, e := finder.Search(ctx, s)
	require.NoError(t, e)
	require.Empty(t, os_)

	s.Flexible = true
	os_, e = finder.Search(ctx, s)
	require.NoError(t, e)
	require.Len(t, os_, 1)
	require.Equal(t, int64(1000000), os_[0].Amount)
	require.Equal(t, []entity.Night{
		{Date: day(1), Amount: 480000},
		{Date: day(2), Amount: 520000},
	}, os_[0].Nights)

	for _, tc := range []struct {
		budget int64
		count  int
	}{
		{0, 0},
		{999999, 0},
		{1000000, 1},
	} {
		s.Budget = &tc.budget
		os_, e = finder.Search(ctx, s)
		require.NoError(t, e)
		require.Len(t, os_, tc.count, "budget=%d", tc.budget)
	}

	i := entity.Intent{
		Guest:     g1,
		Hotel:     h,
		Category:  1,
		Party:     2,
		Arrival:   day(1),
		Departure: day(3),
		Amount:    1000000,
	}
	edit(entity.Edit{
		Kind:     "rate",
		Category: 1,
		Night:    day(2),
		Amount:   560000,
	})
	v, e := writer.Confirm(ctx, guests[i.Guest], i)
	require.ErrorIs(t, e, entity.ErrPrice)
	require.Equal(t, int64(1040000), v.Amount)
	require.Empty(t, v.Code)
	var unconfirmed int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM booking").Scan(&unconfirmed))
	require.Zero(t, unconfirmed, "a changed quote must not write a booking")
	require.Equal(t, []entity.Night{
		{Date: day(1), Amount: 480000},
		{Date: day(2), Amount: 560000},
	}, v.Nights)
	i.Amount = v.Amount

	type res struct {
		v  entity.Receipt
		e  error
		id int64
	}
	ch := make(chan res, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, g := range []int64{g1, g2} {
		wg.Add(1)
		go func(g int64) {
			defer wg.Done()
			<-start
			j := i
			j.Guest = g
			v, e := writer.Confirm(ctx, guests[j.Guest], j)
			ch <- res{v, e, g}
		}(g)
	}
	close(start)
	wg.Wait()
	close(ch)

	var win res
	lost := 0
	for x := range ch {
		if x.e == nil {
			win = x
		} else if errors.Is(x.e, entity.ErrFull) {
			lost++
		} else {
			t.Fatal(x.e)
		}
	}
	require.NotEmpty(t, win.v.Code)
	require.Equal(t, 1, lost)
	var n int
	require.NoError(t, db.QueryRow(
		`select count(*)
		 from booking
		 where status = 'confirmed'`,
	).Scan(&n))
	require.Equal(t, 1, n)

	inventory, e := hotel.Inventory(ctx, rep)
	require.NoError(t, e)
	require.Len(t, inventory, 1)
	require.Equal(t, []string{"Wi-Fi"}, inventory[0].Amenities)
	require.Len(t, inventory[0].Rooms, 1)
	require.Len(t, inventory[0].Categories, 1)
	require.Len(t, inventory[0].Rates, 3)
	require.Equal(t, "4800.00", inventory[0].Rates[0].PriceRub.String())

	history, e := writer.History(ctx, guests[win.id])
	require.NoError(t, e)
	require.Len(t, history, 1)
	require.Equal(t, win.v.Code, history[0].Code)
	require.Equal(t, "10400.00", history[0].AmountRub.String())
	calendar, e := hotel.Calendar(ctx, rep)
	require.NoError(t, e)
	require.Equal(t, history, calendar)
	edit(entity.Edit{
		Kind:     "rate",
		Category: 1,
		Night:    day(1),
		Amount:   123400,
	})

	var fixed int64
	require.NoError(t, db.QueryRow(
		`select (total_rub * 100)::bigint
		 from booking
		 where code = $1`,
		win.v.Code,
	).Scan(&fixed))
	require.Equal(t, win.v.Amount, fixed)

	j := i
	j.Arrival = day(3)
	j.Departure = day(4)
	j.Amount = 300000
	adj, e := writer.Confirm(ctx, guests[j.Guest], j)
	require.NoError(t, e)
	require.ErrorIs(t, writer.Cancel(ctx, guests[g1+g2-win.id], win.v.Code), entity.ErrAccess)
	require.NoError(t, writer.Cancel(ctx, guests[win.id], win.v.Code))
	var status string
	require.NoError(t, db.QueryRow(
		`select status
		 from booking
		 where code = $1`,
		adj.Code,
	).Scan(&status))
	require.Equal(t, "confirmed", status)

	tx, e := db.BeginTx(ctx, nil)
	require.NoError(t, e)
	_, e = tx.Exec(
		`insert into booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
		 select 'rollback', $1, room_id, $2, $3, 2, 1
		 from room
		 limit 1`,
		g1,
		day(1),
		day(3),
	)
	require.NoError(t, e)
	require.NoError(t, tx.Rollback())
	require.NoError(t, db.QueryRow(
		`select count(*)
		 from booking
		 where code = 'rollback'`,
	).Scan(&n))
	require.Zero(t, n)
	edit(entity.Edit{
		Kind:     "room",
		Category: 1,
		Room:     "205",
	})

	_, e = db.Exec(
		`insert into booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
		 select
		     'part-' || room_no,
		     $1,
		     room_id,
		     case room_no when '204' then $2::date else $3::date end,
		     case room_no when '204' then $3::date else $4::date end,
		     2,
		     1
		 from room`,
		g1,
		day(1),
		day(2),
		day(3),
	)
	require.NoError(t, e)

	s.Flexible = false
	s.Budget = nil
	s.Arrival = day(1)
	s.Departure = day(3)
	os_, e = finder.Search(ctx, s)
	require.NoError(t, e)
	require.Empty(t, os_)

	t.Run("database_rejects_competing_connection_and_late_cancel", func(t *testing.T) {
		checkExclusion(t, db, g1)
	})
	t.Run("category_capacity_protects_confirmed_stays", func(t *testing.T) {
		checkCategoryCapacity(t, db, g1)
	})
}
