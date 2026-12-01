package grpc

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	rpc "github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
)

type fakeService struct {
	calls []string
	in    entity.Credentials
	token string
	p     entity.Principal
	err   error
}

func (f *fakeService) Register(_ context.Context, in entity.Credentials) (entity.Session, error) {
	f.in = in
	f.calls = append(f.calls, "register")
	return entity.Session{
		Token:     "fixture",
		Principal: f.p,
	}, f.err
}

func (f *fakeService) Login(_ context.Context, in entity.Credentials) (entity.Session, error) {
	f.in = in
	f.calls = append(f.calls, "login")
	return entity.Session{
		Token:     "fixture",
		Principal: f.p,
	}, f.err
}

func (f *fakeService) Resolve(_ context.Context, token string) (entity.Principal, error) {
	f.token = token
	f.calls = append(f.calls, "resolve")
	return f.p, f.err
}

func (f *fakeService) Logout(_ context.Context, token string) error {
	f.token = token
	f.calls = append(f.calls, "logout")
	return f.err
}

func TestServerTranslatesRequestsAndResponses(t *testing.T) {
	f := &fakeService{
		p: entity.Principal{
			Role:      entity.Representative,
			AccountID: 42,
			HotelID:   19,
			Name:      "office",
		},
	}
	s := New(f)
	in := &rpc.Credentials{
		Email:    "Guest@Example.invalid",
		Name:     "Guest",
		Password: "test input",
		Role:     "guest",
	}
	for _, call := range []func(context.Context, *rpc.Credentials) (*rpc.Session, error){
		s.Register,
		s.Login,
	} {
		session, err := call(context.Background(), in)
		require.NoError(t, err)
		require.Equal(t, entity.Credentials{
			Email:    in.Email,
			Name:     in.Name,
			Password: in.Password,
			Role:     entity.Guest,
		}, f.in)
		require.Equal(t, "fixture", session.GetToken())
		checkPrincipal(t, session.GetPrincipal(), f.p)
	}

	token := &rpc.Token{Token: "  fixture  "}
	p, err := s.Resolve(context.Background(), token)
	require.NoError(t, err)
	checkPrincipal(t, p, f.p)
	require.Equal(t, token.Token, f.token)

	f.token = ""
	empty, err := s.Logout(context.Background(), token)
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Equal(t, token.Token, f.token)
	require.Equal(t, []string{"register", "login", "resolve", "logout"}, f.calls)
}

func checkPrincipal(t *testing.T, got *rpc.Principal, want entity.Principal) {
	t.Helper()
	require.Equal(t, string(want.Role), got.GetRole())
	require.Equal(t, want.AccountID, got.GetAccountId())
	require.Equal(t, want.HotelID, got.GetHotelId())
	require.Equal(t, want.Name, got.GetName())
}

func TestServerDoesNotReturnResponseOnError(t *testing.T) {
	s := New(&fakeService{err: entity.ErrUnauthenticated})
	ctx := context.Background()
	for _, call := range []func(context.Context, *rpc.Credentials) (*rpc.Session, error){
		s.Register,
		s.Login,
	} {
		msg, e := call(ctx, &rpc.Credentials{})
		require.Nil(t, msg)
		require.Equal(t, codes.Unauthenticated, status.Code(e))
	}
	p, e := s.Resolve(ctx, &rpc.Token{})
	require.Nil(t, p)
	require.Equal(t, codes.Unauthenticated, status.Code(e))
	empty, e := s.Logout(ctx, &rpc.Token{})
	require.Nil(t, empty)
	require.Equal(t, codes.Unauthenticated, status.Code(e))
}

func TestRPCErrorMasksCauseAndPreservesCode(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code codes.Code
	}{
		{entity.ErrInvalidArgument, codes.InvalidArgument},
		{entity.ErrAlreadyExists, codes.AlreadyExists},
		{entity.ErrUnauthenticated, codes.Unauthenticated},
		{entity.ErrUnavailable, codes.Unavailable},
		{entity.ErrInternal, codes.Internal},
		{errors.New("private storage diagnostic"), codes.Internal},
	} {
		got := status.Convert(rpcError(fmt.Errorf("sensitive context: %w", tc.err)))
		require.Equal(t, tc.code, got.Code())
		require.Equal(t, tc.code.String(), got.Message())
	}
}
