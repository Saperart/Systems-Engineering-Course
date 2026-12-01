package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

// Only Resolve is available: the access check must not open or revoke a session.
type resolverSpy struct {
	principal entity.Principal
	tokens    []string
}

func (s *resolverSpy) Resolve(_ context.Context, token string) (entity.Principal, error) {
	s.tokens = append(s.tokens, token)
	return s.principal, nil
}

func TestHotelScopeComesFromResolvedHotelNotAccount(t *testing.T) {
	rpc := &resolverSpy{
		principal: entity.Principal{
			Role:      "rep",
			AccountID: 9,
			HotelID:   35,
		},
	}
	scope, err := NewAccess(rpc).Hotel(context.Background(), "current-session")
	require.NoError(t, err)
	require.Equal(t, int64(35), scope.ID())
	require.Equal(t, []string{"current-session"}, rpc.tokens)
}

func TestGuestCannotAcquireHotelScopeEvenWithAHotelID(t *testing.T) {
	rpc := &resolverSpy{
		principal: entity.Principal{
			Role:      "guest",
			AccountID: 9,
			HotelID:   35,
		},
	}
	scope, err := NewAccess(rpc).Hotel(context.Background(), "guest-session")
	require.ErrorIs(t, err, entity.ErrAccess)
	require.Zero(t, scope.ID())
	require.Equal(t, []string{"guest-session"}, rpc.tokens)
}

func TestHotelRepresentativeCannotAcquireGuestScope(t *testing.T) {
	rpc := &resolverSpy{
		principal: entity.Principal{
			Role:      "rep",
			AccountID: 9,
			HotelID:   35,
		},
	}
	scope, err := NewAccess(rpc).Guest(context.Background(), "rep-session")
	require.ErrorIs(t, err, entity.ErrAccess)
	require.Zero(t, scope.ID())
}
