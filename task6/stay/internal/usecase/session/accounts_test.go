package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type accountSpy struct {
	Identity
	events     []string
	resolveErr error
}

func (s *accountSpy) Resolve(context.Context, string) (entity.Principal, error) {
	s.events = append(s.events, "resolve")
	return entity.Principal{}, s.resolveErr
}

func (s *accountSpy) Logout(context.Context, string) error {
	s.events = append(s.events, "revoke")
	return nil
}

func TestLogoutOnlyRevokesResolvedSession(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		events []string
	}{
		{"expired", entity.ErrUnauthenticated, []string{"resolve"}},
		{"valid", nil, []string{"resolve", "revoke"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &accountSpy{resolveErr: tc.err}
			err := New(r).Logout(context.Background(), "cookie")
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.events, r.events)
		})
	}
}
