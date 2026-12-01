package usecase

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
)

func (s *Service) Login(ctx context.Context, in entity.Credentials) (entity.Session, error) {
	email, ok := emailKey(in.Email)
	if !ok {
		return entity.Session{}, entity.ErrUnauthenticated
	}
	role := in.Role
	switch role {
	case "":
		role = entity.Guest
	case entity.Guest, entity.Representative:
	default:
		return entity.Session{}, entity.ErrInvalidArgument
	}

	account, err := s.repo.FindAccount(ctx, role, email)
	if err != nil ||
		bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(in.Password)) != nil {
		return entity.Session{}, entity.ErrUnauthenticated
	}

	token, digest, err := newToken()
	if err != nil {
		return entity.Session{}, err
	}
	if err := s.repo.SaveSession(ctx, account.Principal, digest); err != nil {
		return entity.Session{}, err
	}
	return entity.Session{
		Token:     token,
		Principal: account.Principal,
	}, nil
}
