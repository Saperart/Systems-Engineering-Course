//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// Independent physical connections. PostgreSQL must block the second insert itself, even without the application lock.
func checkExclusion(t *testing.T, db *sql.DB, guest int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	a, e := db.Conn(ctx)
	require.NoError(t, e)
	defer a.Close()
	b, e := db.Conn(ctx)
	require.NoError(t, e)
	defer b.Close()

	var pid int
	require.NoError(t, b.QueryRowContext(ctx, "select pg_backend_pid()").Scan(&pid))
	tx, e := a.BeginTx(ctx, nil)
	require.NoError(t, e)
	defer tx.Rollback()

	ins := `insert into booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
	select $1, $2, min(room_id), current_date + 90, current_date + 91, 1, 1
	from room`
	_, e = tx.ExecContext(ctx, ins, "race-a", guest)
	require.NoError(t, e)

	done := make(chan error, 1)
	go func() {
		_, e := b.ExecContext(ctx, ins, "race-b", guest)
		done <- e
	}()
	require.Eventually(t, func() bool {
		var waiting bool
		err := db.QueryRowContext(
			ctx,
			`select coalesce(wait_event_type = 'Lock', false)
			 from pg_stat_activity
			 where pid = $1`,
			pid,
		).Scan(&waiting)
		return err == nil && waiting
	}, 4*time.Second, 20*time.Millisecond)
	require.NoError(t, tx.Commit())
	e = <-done

	var pe *pgconn.PgError
	require.True(t, errors.As(e, &pe))
	require.Equal(t, "23P01", pe.Code)

	var n int
	require.NoError(t, db.QueryRowContext(
		ctx,
		`select count(*)
		 from booking
		 where code in ('race-a', 'race-b')`,
	).Scan(&n))
	require.Equal(t, 1, n)
	_, e = db.ExecContext(
		ctx,
		`insert into booking (code, guest_id, room_id, arrive_on, leave_on, guests, total_rub)
		 select 'past', $1, min(room_id), current_date - 2, current_date - 1, 1, 1
		 from room`,
		guest,
	)
	require.NoError(t, e)
	_, e = db.ExecContext(
		ctx,
		`update booking
		 set status = 'cancelled'
		 where code = 'past'`,
	)
	require.Error(t, e)
	require.True(t, errors.As(e, &pe))
	require.Equal(t, "23514", pe.Code)
}
