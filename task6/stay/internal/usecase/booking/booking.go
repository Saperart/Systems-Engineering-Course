package booking

import (
	"context"
	"encoding/hex"
	"math"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

type Repository interface {
	Reserve(context.Context, entity.Intent) (entity.Receipt, error)
	Cancel(context.Context, int64, string) error
	History(context.Context, int64) ([]entity.Booking, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) Service {
	return Service{repo: repo}
}

func (s Service) Confirm(
	ctx context.Context,
	guest session.GuestScope,
	i entity.Intent,
) (entity.Receipt, error) {
	if guest.ID() == 0 {
		return entity.Receipt{}, entity.ErrAccess
	}
	i.Guest = guest.ID()
	if i.RequestKey != "" {
		if len(i.RequestKey) != 32 {
			return entity.Receipt{}, entity.ErrInput
		}
		if _, err := hex.DecodeString(i.RequestKey); err != nil {
			return entity.Receipt{}, entity.ErrInput
		}
	}
	if i.Hotel < 1 || i.Category < 1 || i.Party < 1 ||
		i.Amount < 1 || i.Amount > math.MaxInt64/100 ||
		!entity.ValidDates(i.Arrival, i.Departure) {
		return entity.Receipt{}, entity.ErrInput
	}
	return s.repo.Reserve(ctx, i)
}

func (s Service) Cancel(ctx context.Context, guest session.GuestScope, code string) error {
	if guest.ID() == 0 {
		return entity.ErrAccess
	}
	return s.repo.Cancel(ctx, guest.ID(), code)
}

func (s Service) History(ctx context.Context, guest session.GuestScope) ([]entity.Booking, error) {
	if guest.ID() == 0 {
		return nil, entity.ErrAccess
	}
	return s.repo.History(ctx, guest.ID())
}
