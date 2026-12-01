package usecase

import (
	"context"
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/port"
)

type sessionSpy struct {
	port.Repository
	lookedUp, deleted entity.TokenDigest
	principal         entity.Principal
	err               error
}

func (s *sessionSpy) LookupSession(
	_ context.Context,
	digest entity.TokenDigest,
) (entity.Principal, error) {
	s.lookedUp = digest
	return s.principal, s.err
}

func (s *sessionSpy) DeleteSession(_ context.Context, digest entity.TokenDigest) error {
	s.deleted = digest
	return s.err
}

func TestResolveAndLogoutUseDigestOfExactToken(t *testing.T) {
	token := "  token fixture  "
	digest := entity.TokenDigest(sha256.Sum256([]byte(token)))
	repo := &sessionSpy{
		principal: entity.Principal{
			Role:      entity.Representative,
			AccountID: 27,
			HotelID:   11,
			Name:      "office",
		},
	}
	svc := New(repo)
	p, err := svc.Resolve(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, repo.principal, p)
	require.Equal(t, digest, repo.lookedUp)
	require.NoError(t, svc.Logout(context.Background(), token))
	require.Equal(t, digest, repo.deleted)
}

func TestResolveAndLogoutPreserveStoreErrors(t *testing.T) {
	for _, err := range []error{entity.ErrUnauthenticated, entity.ErrUnavailable} {
		repo := &sessionSpy{err: err}
		p, e := New(repo).Resolve(context.Background(), "")
		require.ErrorIs(t, e, err)
		require.Zero(t, p)
	}
	repo := &sessionSpy{err: entity.ErrInternal}
	require.ErrorIs(t, New(repo).Logout(context.Background(), ""), entity.ErrInternal)
}
