package usecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/port"
)

type loginSpy struct {
	port.Repository
	account          entity.Account
	findErr, saveErr error
	finding          entity.Role
	email            string
	savedFor         entity.Principal
	digests          []entity.TokenDigest
}

func (s *loginSpy) FindAccount(
	_ context.Context,
	role entity.Role,
	email string,
) (entity.Account, error) {
	s.finding, s.email = role, email
	return s.account, s.findErr
}

func (s *loginSpy) SaveSession(_ context.Context, p entity.Principal, digest entity.TokenDigest) error {
	s.savedFor = p
	s.digests = append(s.digests, digest)
	return s.saveErr
}

func TestLoginIssuesDistinctSessionsForAuthorizedAccount(t *testing.T) {
	password := "login fixture"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)

	for _, tc := range []struct {
		role entity.Role
		p    entity.Principal
	}{
		{
			"",
			entity.Principal{
				Role:      entity.Guest,
				AccountID: 22,
				Name:      "Guest",
			},
		},
		{
			entity.Guest,
			entity.Principal{
				Role:      entity.Guest,
				AccountID: 22,
				Name:      "Guest",
			},
		},
		{
			entity.Representative,
			entity.Principal{
				Role:      entity.Representative,
				AccountID: 19,
				HotelID:   31,
				Name:      "login@example.com",
			},
		},
	} {
		t.Run(string(tc.role), func(t *testing.T) {
			repo := &loginSpy{
				account: entity.Account{
					Principal:    tc.p,
					PasswordHash: string(hash),
				},
			}
			svc := New(repo)
			in := entity.Credentials{
				Email:    " Login@Example.com ",
				Role:     tc.role,
				Password: password,
			}
			var prev string
			for i := 0; i < 2; i++ {
				session, err := svc.Login(context.Background(), in)
				require.NoError(t, err)
				require.Equal(t, tc.p.Role, repo.finding)
				require.Equal(t, "login@example.com", repo.email)
				require.Equal(t, tc.p, repo.savedFor)
				require.Equal(t, tc.p, session.Principal)
				require.Len(t, repo.digests, i+1)
				require.Equal(
					t,
					entity.TokenDigest(sha256.Sum256([]byte(session.Token))),
					repo.digests[i],
				)
				require.NotEqual(t, prev, session.Token)
				prev = session.Token
			}
		})
	}
}

func TestLoginFailureNeverIssuesToken(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("login fixture"), bcrypt.MinCost)
	require.NoError(t, err)

	for _, tc := range []struct {
		name, email, password  string
		role                   entity.Role
		findErr, saveErr, want error
		found, saved           bool
	}{
		{
			"invalid email before role",
			"bad", "", "other",
			nil, nil, entity.ErrUnauthenticated,
			false, false,
		},
		{
			"invalid role",
			"a@example.com", "", "other",
			nil, nil, entity.ErrInvalidArgument,
			false, false,
		},
		{
			"masked lookup failure",
			"a@example.com", "login fixture", "guest",
			errors.New("lookup failed"), nil, entity.ErrUnauthenticated,
			true, false,
		},
		{
			"bad password",
			"a@example.com", "wrong", "rep",
			nil, nil, entity.ErrUnauthenticated,
			true, false,
		},
		{
			"session write failed",
			"a@example.com", "login fixture", "guest",
			nil, entity.ErrInternal, entity.ErrInternal,
			true, true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &loginSpy{
				account: entity.Account{PasswordHash: string(hash)},
				findErr: tc.findErr,
				saveErr: tc.saveErr,
			}
			session, err := New(repo).Login(context.Background(), entity.Credentials{
				Email:    tc.email,
				Password: tc.password,
				Role:     tc.role,
			})
			require.ErrorIs(t, err, tc.want)
			require.Zero(t, session)
			require.Equal(t, tc.found, repo.email != "")
			require.Equal(t, tc.saved, len(repo.digests) > 0)
		})
	}
}
