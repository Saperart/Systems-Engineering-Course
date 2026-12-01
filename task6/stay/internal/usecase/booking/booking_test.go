package booking

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

type repositorySpy struct {
	Repository
	mock.Mock
}

func (r *repositorySpy) Reserve(_ context.Context, i entity.Intent) (entity.Receipt, error) {
	args := r.Called(i)
	return args.Get(0).(entity.Receipt), args.Error(1)
}

type fixedUser struct{}

func (fixedUser) Resolve(context.Context, string) (entity.Principal, error) {
	return entity.Principal{
		Role:      "guest",
		AccountID: 7,
	}, nil
}

func TestInvalidStayDoesNotReachDatabase(t *testing.T) {
	r := new(repositorySpy)
	ctx := context.Background()
	guest, e := session.NewAccess(fixedUser{}).Guest(ctx, "session")
	require.NoError(t, e)
	_, e = New(r).Confirm(ctx, guest, entity.Intent{
		Hotel:     1,
		Category:  1,
		Party:     2,
		Arrival:   "2030-07-04",
		Departure: "2030-07-04",
		Amount:    9900,
	})
	require.ErrorIs(t, e, entity.ErrInput)
	r.AssertNumberOfCalls(t, "Reserve", 0)
}

func TestConfirmedRequestUsesRepositoryOnce(t *testing.T) {
	r := new(repositorySpy)
	ctx := context.Background()
	guest, e := session.NewAccess(fixedUser{}).Guest(ctx, "session")
	require.NoError(t, e)
	i := entity.Intent{
		Guest:     123,
		Hotel:     1,
		Category:  1,
		Party:     1,
		Arrival:   "2030-08-03",
		Departure: "2030-08-04",
		Amount:    10000,
	}
	want := i
	want.Guest = 7
	r.On("Reserve", want).Return(entity.Receipt{Code: "K-TEST"}, nil).Once()
	result, e := New(r).Confirm(ctx, guest, i)
	require.NoError(t, e)
	require.Equal(t, "K-TEST", result.Code)
	r.AssertExpectations(t)
}
