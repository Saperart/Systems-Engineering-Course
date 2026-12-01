package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/port"
)

type Service struct {
	repo port.Repository
}

func New(repo port.Repository) *Service {
	return &Service{repo: repo}
}

func emailKey(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	return email, err == nil && addr.Address == email && len(email) <= 254
}

func tokenDigest(token string) entity.TokenDigest {
	return sha256.Sum256([]byte(token))
}

func newToken() (string, entity.TokenDigest, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", entity.TokenDigest{}, entity.ErrInternal
	}
	token := hex.EncodeToString(buf[:])
	return token, tokenDigest(token), nil
}

func (s *Service) Register(ctx context.Context, in entity.Credentials) (entity.Session, error) {
	email, ok := emailKey(in.Email)
	name := strings.TrimSpace(in.Name)
	if !ok || name == "" || len(name) > 160 ||
		len(in.Password) < 8 || len(in.Password) > 72 ||
		in.Role == entity.Representative {
		return entity.Session{}, entity.ErrInvalidArgument
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return entity.Session{}, entity.ErrInternal
	}
	token, digest, err := newToken()
	if err != nil {
		return entity.Session{}, err
	}

	id, err := s.repo.CreateGuestWithSession(ctx, entity.NewGuest{
		Email:        email,
		Name:         name,
		PasswordHash: string(hash),
	}, digest)
	if err != nil {
		return entity.Session{}, err
	}
	return entity.Session{
		Token: token,
		Principal: entity.Principal{
			Role:      entity.Guest,
			AccountID: id,
			Name:      name,
		},
	}, nil
}
