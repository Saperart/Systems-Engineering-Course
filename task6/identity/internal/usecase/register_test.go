package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/port"
)

// Only the atomic registration operation is implemented. An unexpected separate
// account or session operation would fail the test instead of silently succeeding.
type registerSpy struct {
	port.Repository
	guest  entity.NewGuest
	digest entity.TokenDigest
	calls  int
	err    error
}

func (s *registerSpy) CreateGuestWithSession(
	_ context.Context,
	guest entity.NewGuest,
	digest entity.TokenDigest,
) (int64, error) {
	s.calls++
	s.guest, s.digest = guest, digest
	return 17, s.err
}

func TestRegisterRejectsInvalidInputBeforeWriting(t *testing.T) {
	for name, change := range map[string]func(*entity.Credentials){
		"malformed email": func(in *entity.Credentials) {
			in.Email = "guest"
		},
		"display name in email": func(in *entity.Credentials) {
			in.Email = "Guest <guest@example.com>"
		},
		"long email": func(in *entity.Credentials) {
			in.Email = strings.Repeat("a", 244) + "@example.com"
		},
		"blank name": func(in *entity.Credentials) {
			in.Name = "  "
		},
		"long name": func(in *entity.Credentials) {
			in.Name = strings.Repeat("Я", 81)
		},
		"short password": func(in *entity.Credentials) {
			in.Password = "short"
		},
		"long password": func(in *entity.Credentials) {
			in.Password = strings.Repeat("p", 73)
		},
		"self-provisioned rep": func(in *entity.Credentials) {
			in.Role = entity.Representative
		},
	} {
		t.Run(name, func(t *testing.T) {
			in := entity.Credentials{
				Email:    "guest@example.com",
				Name:     "Guest",
				Password: "guest fixture",
			}
			change(&in)
			repo := new(registerSpy)
			session, err := New(repo).Register(context.Background(), in)
			require.ErrorIs(t, err, entity.ErrInvalidArgument)
			require.Zero(t, session)
			require.Zero(t, repo.calls)
		})
	}
}

func TestRegisterDoesNotReturnTokenWhenWriteFails(t *testing.T) {
	for _, want := range []error{entity.ErrAlreadyExists, entity.ErrUnavailable, entity.ErrInternal} {
		repo := &registerSpy{err: want}
		session, err := New(repo).Register(context.Background(), entity.Credentials{
			Email:    "guest@example.com",
			Name:     "Guest",
			Password: "guest fixture",
		})
		require.ErrorIs(t, err, want)
		require.Zero(t, session)
	}
}

func TestRegisterCreatesGuestAndSessionTogether(t *testing.T) {
	repo := new(registerSpy)
	in := entity.Credentials{
		Email:    "  GuEst@Example.com ",
		Name:     "  Ирина  ",
		Password: "guest fixture",
		Role:     "other",
	}
	session, err := New(repo).Register(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, 1, repo.calls)

	require.Equal(t, "guest@example.com", repo.guest.Email)
	require.Equal(t, "Ирина", repo.guest.Name)
	require.NoError(
		t,
		bcrypt.CompareHashAndPassword([]byte(repo.guest.PasswordHash), []byte(in.Password)),
	)

	cost, err := bcrypt.Cost([]byte(repo.guest.PasswordHash))
	require.NoError(t, err)
	require.Equal(t, bcrypt.DefaultCost, cost)

	raw, err := hex.DecodeString(session.Token)
	require.NoError(t, err)
	require.Len(t, raw, 32)
	require.Equal(t, entity.TokenDigest(sha256.Sum256([]byte(session.Token))), repo.digest)
	require.Equal(t, entity.Principal{
		Role:      entity.Guest,
		AccountID: 17,
		Name:      "Ирина",
	}, session.Principal)
}
