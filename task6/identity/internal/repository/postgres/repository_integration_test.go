//go:build integration

package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/database"
)

// Run against a disposable, migrated PostgreSQL database.
func TestFailedSessionInsertRollsBackNewGuest(t *testing.T) {
	dsn := os.Getenv("IDENTITY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires IDENTITY_TEST_DATABASE_URL pointing to a migrated test database")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	repo := New(db)

	var digest entity.TokenDigest
	_, err = rand.Read(digest[:])
	require.NoError(t, err)
	prefix := hex.EncodeToString(digest[:8])
	first := entity.NewGuest{
		Email:        prefix + "-a@example.invalid",
		Name:         "Fixture A",
		PasswordHash: "test digest",
	}
	second := entity.NewGuest{
		Email:        prefix + "-b@example.invalid",
		Name:         "Fixture B",
		PasswordHash: "test digest",
	}

	t.Cleanup(func() {
		_, e := db.ExecContext(
			ctx,
			`DELETE FROM web_session
			 WHERE digest = $1`,
			digest[:],
		)
		if e != nil {
			t.Error(e)
		}
		_, e = db.ExecContext(
			ctx,
			`DELETE FROM guest_account
			 WHERE email IN ($1, $2)`,
			first.Email,
			second.Email,
		)
		if e != nil {
			t.Error(e)
		}
	})

	id, err := repo.CreateGuestWithSession(ctx, first, digest)
	require.NoError(t, err)

	// Same digest, different email: the second INSERT (session) fails.
	_, err = repo.CreateGuestWithSession(ctx, second, digest)
	require.ErrorIs(t, err, entity.ErrInternal)
	var count int
	require.NoError(t, db.QueryRowContext(
		ctx,
		`SELECT count(*)
		 FROM guest_account
		 WHERE email = $1`,
		second.Email,
	).Scan(&count))
	require.Zero(t, count)

	p, err := repo.LookupSession(ctx, digest)
	require.NoError(t, err)
	require.Equal(t, entity.Principal{
		Role:      entity.Guest,
		AccountID: id,
		Name:      first.Name,
	}, p)

	_, err = repo.CreateGuestWithSession(ctx, first, digest)
	require.ErrorIs(t, err, entity.ErrAlreadyExists)

	_, err = db.ExecContext(
		ctx,
		`UPDATE web_session
		 SET expires_at = now()
		 WHERE digest = $1`,
		digest[:],
	)
	require.NoError(t, err)
	_, err = repo.LookupSession(ctx, digest)
	require.ErrorIs(t, err, entity.ErrUnauthenticated)
}
