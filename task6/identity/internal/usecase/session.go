package usecase

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
)

func (s *Service) Resolve(ctx context.Context, token string) (entity.Principal, error) {
	return s.repo.LookupSession(ctx, tokenDigest(token))
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, tokenDigest(token))
}
