//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	stayhttp "github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/controller/http"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/repository/postgres"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/catalog"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

func checkCategoryCapacity(t *testing.T, db *sql.DB, guest int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Use a hotel whose local day differs from the database day, even on a UTC server.
	newHotel := func() int64 {
		t.Helper()
		var id int64
		err := db.QueryRowContext(
			ctx,
			`INSERT INTO hotel (name, city, address, time_zone)
			 VALUES (
			     'Capacity',
			     'Test',
			     'Test',
			     CASE
			         WHEN (now() AT TIME ZONE 'Pacific/Kiritimati')::date <> current_date
			             THEN 'Pacific/Kiritimati'
			         ELSE 'Etc/GMT+12'
			     END
			 )
			 RETURNING hotel_id`,
		).Scan(&id)
		require.NoError(t, err)
		return id
	}
	h, other := newHotel(), newHotel()
	repo := postgres.New(db)
	newRoom := func(hotel int64, category int16, room string) int64 {
		t.Helper()
		require.NoError(t, repo.Edit(ctx, hotel, entity.Edit{
			Kind:     "category",
			Category: category,
			Name:     fmt.Sprintf("Class %d", category),
			Capacity: 4,
		}))
		var id int64
		require.NoError(t, db.QueryRowContext(
			ctx,
			`INSERT INTO room (hotel_id, category_no, room_no)
			 VALUES ($1, $2, $3)
			 RETURNING room_id`,
			hotel,
			category,
			room,
		).Scan(&id))
		return id
	}

	room := newRoom(h, 1, "A")
	pastRoom := newRoom(h, 1, "B")
	otherClass, otherHotel := newRoom(h, 2, "C"), newRoom(other, 1, "A")

	const addStay = `INSERT INTO booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
	SELECT $1, $2, $3, today + $4::int, today + $5::int, $6, 1
	FROM (
	    SELECT (statement_timestamp() AT TIME ZONE h.time_zone)::date AS today
	    FROM hotel h
	    JOIN room r USING (hotel_id)
	    WHERE r.room_id = $3
	) d`
	for _, stay := range []struct {
		code             string
		room             int64
		from, to, guests int
	}{
		{"cap-finished", pastRoom, -2, 0, 4}, // departure day is no longer occupied
		{"cap-ongoing", room, -1, 1, 2},
		{"cap-other-category", otherClass, 3, 5, 4},
		{"cap-other-hotel", otherHotel, 3, 5, 4},
	} {
		_, err := db.ExecContext(
			ctx,
			addStay,
			stay.code,
			guest,
			stay.room,
			stay.from,
			stay.to,
			stay.guests,
		)
		require.NoError(t, err)
	}

	access := session.NewAccess(fixtureUser{
		entity.Principal{
			Role:    "rep",
			HotelID: h,
		},
	})
	handler := (stayhttp.Server{
		Accounts: session.Accounts{Access: access},
		Hotel:    catalog.NewHotel(repo),
	}).Handler()

	edit := func(name string, capacity int) *httptest.ResponseRecorder {
		body := fmt.Sprintf(
			`{"kind":"category","category":1,"name":%q,"capacity":%d}`,
			name,
			capacity,
		)
		req := httptest.NewRequestWithContext(
			ctx,
			http.MethodPost,
			"/api/inventory",
			strings.NewReader(body),
		)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{
			Name:  "keys_session",
			Value: "test",
		})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	checkRow := func(name string, capacity int) {
		t.Helper()
		var gotName string
		var gotCapacity int
		require.NoError(t, db.QueryRowContext(
			ctx,
			`SELECT name, capacity
			 FROM room_category
			 WHERE hotel_id = $1
			   AND category_no = 1`,
			h,
		).Scan(&gotName, &gotCapacity))
		require.Equal(t, name, gotName)
		require.Equal(t, capacity, gotCapacity)
	}

	conflict := func(res *httptest.ResponseRecorder) {
		t.Helper()
		require.Equal(t, http.StatusConflict, res.Code, res.Body.String())
		require.JSONEq(
			t,
			`{"error":"Нельзя уменьшить вместимость: в подтверждённой брони больше гостей"}`,
			res.Body.String(),
		)
	}

	// The booking commits while the edit waits on the hotel: the guard needs a fresh snapshot after the lock.
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	var pid int
	require.NoError(t, tx.QueryRowContext(
		ctx,
		`SELECT pg_backend_pid()
		 FROM hotel
		 WHERE hotel_id = $1
		 FOR UPDATE`,
		h,
	).Scan(&pid))
	_, err = tx.ExecContext(
		ctx,
		addStay,
		"cap-future",
		guest,
		room,
		3,
		5,
		4,
	)
	require.NoError(t, err)

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		defer close(done)
		done <- edit("Rejected", 3)
	}()
	defer func() {
		cancel()
		_ = tx.Rollback()
		<-done // join the request even if the wait assertion fails
	}()

	require.Eventually(t, func() bool {
		var waiting bool
		err := db.QueryRowContext(
			ctx,
			`SELECT EXISTS (
			     SELECT FROM pg_stat_activity
			     WHERE $1 = ANY(pg_blocking_pids(pid))
			 )`,
			pid,
		).Scan(&waiting)
		return err == nil && waiting
	}, 5*time.Second, 20*time.Millisecond)
	require.NoError(t, tx.Commit())

	conflict(<-done)
	checkRow("Class 1", 4)
	require.Equal(t, http.StatusOK, edit("Same", 4).Code)
	checkRow("Same", 4)
	require.Equal(t, http.StatusOK, edit("Larger", 5).Code)
	checkRow("Larger", 5)

	require.NoError(t, repo.Cancel(ctx, guest, "cap-future"))
	require.Equal(t, http.StatusOK, edit("Fits remaining stay", 2).Code)
	checkRow("Fits remaining stay", 2)
	conflict(edit("Too small for current stay", 1))
	checkRow("Fits remaining stay", 2)
}
