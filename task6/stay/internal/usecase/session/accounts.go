package session

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type Identity interface {
	CurrentUser
	Register(context.Context, entity.Credentials) (entity.Session, error)
	Login(context.Context, entity.Credentials) (entity.Session, error)
	Logout(context.Context, string) error
}

type Accounts struct {
	Access
	identity Identity
}

func New(i Identity) Accounts {
	return Accounts{
		Access:   NewAccess(i),
		identity: i,
	}
}

func (s Accounts) Register(ctx context.Context, c entity.Credentials) (entity.Session, error) {
	return s.identity.Register(ctx, c)
}

func (s Accounts) Login(ctx context.Context, c entity.Credentials) (entity.Session, error) {
	return s.identity.Login(ctx, c)
}

func (s Accounts) Logout(ctx context.Context, token string) error {
	if _, err := s.Me(ctx, token); err != nil {
		return err
	}
	return s.identity.Logout(ctx, token)
}
