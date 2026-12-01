package identitygrpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type fakeRPC struct {
	rpc.IdentityClient
	got string
	err error
}

func (f *fakeRPC) Resolve(
	_ context.Context,
	t *rpc.Token,
	_ ...grpc.CallOption,
) (*rpc.Principal, error) {
	f.got = t.Token
	return &rpc.Principal{
		Role:      "rep",
		AccountId: 1,
		HotelId:   3,
		Name:      "Павел",
	}, f.err
}

func TestResolveTranslatesRPCErrorAndPrincipal(t *testing.T) {
	f := new(fakeRPC)
	adapter := New(f)
	p, err := adapter.Resolve(context.Background(), "session")
	require.NoError(t, err)
	require.Equal(t, "session", f.got)
	require.Equal(t, entity.Principal{
		Role:      "rep",
		AccountID: 1,
		HotelID:   3,
		Name:      "Павел",
	}, p)
	f.err = status.Error(codes.Unauthenticated, "expired")
	_, err = adapter.Resolve(context.Background(), "old")
	require.ErrorIs(t, err, entity.ErrUnauthenticated)
}
