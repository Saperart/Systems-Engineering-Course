package session

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type CurrentUser interface {
	Resolve(context.Context, string) (entity.Principal, error)
}

type Access struct {
	current CurrentUser
}

func NewAccess(current CurrentUser) Access {
	return Access{current: current}
}

func (a Access) Me(ctx context.Context, token string) (entity.Principal, error) {
	return a.current.Resolve(ctx, token)
}

// HotelScope contains the hotel from Identity, never an ID from the HTTP request.
type HotelScope struct {
	id int64
}

func (h HotelScope) ID() int64 {
	return h.id
}

func (a Access) Hotel(ctx context.Context, token string) (HotelScope, error) {
	p, err := a.Me(ctx, token)
	if err != nil {
		return HotelScope{}, err
	}
	if p.Role != "rep" || p.HotelID < 1 {
		return HotelScope{}, entity.ErrAccess
	}
	return HotelScope{p.HotelID}, nil
}

// GuestScope binds all guest operations to one verified account.
type GuestScope struct {
	id int64
}

func (g GuestScope) ID() int64 {
	return g.id
}

func (a Access) Guest(ctx context.Context, token string) (GuestScope, error) {
	p, err := a.Me(ctx, token)
	if err != nil {
		return GuestScope{}, err
	}
	if p.Role != "guest" || p.AccountID < 1 {
		return GuestScope{}, entity.ErrAccess
	}
	return GuestScope{p.AccountID}, nil
}
