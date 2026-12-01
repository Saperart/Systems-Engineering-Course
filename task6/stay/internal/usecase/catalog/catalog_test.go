package catalog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type offerSpy struct {
	calls []entity.Search
}

func (s *offerSpy) Search(_ context.Context, q entity.Search) ([]entity.Offer, error) {
	s.calls = append(s.calls, q)
	return []entity.Offer{}, nil
}

func TestSearchDistinguishesZeroBudgetFromNegativeBudget(t *testing.T) {
	r := new(offerSpy)
	svc := NewSearch(r)
	budget := int64(-1)
	q := entity.Search{
		City:      "Казань",
		Arrival:   "2030-07-04",
		Departure: "2030-07-06",
		Party:     2,
		Budget:    &budget,
	}
	_, err := svc.Search(context.Background(), q)
	require.ErrorIs(t, err, entity.ErrInput)
	require.Empty(t, r.calls)
	budget = 0
	got, err := svc.Search(context.Background(), q)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, []entity.Search{q}, r.calls)
}
