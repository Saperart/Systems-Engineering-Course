package port

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
)

// Repository stores credentials and sessions; CreateGuestWithSession must commit
// both writes together, or leave neither visible.
type Repository interface {
	CreateGuestWithSession(context.Context, entity.NewGuest, entity.TokenDigest) (int64, error)
	FindAccount(context.Context, entity.Role, string) (entity.Account, error)
	SaveSession(context.Context, entity.Principal, entity.TokenDigest) error
	LookupSession(context.Context, entity.TokenDigest) (entity.Principal, error)
	DeleteSession(context.Context, entity.TokenDigest) error
}
