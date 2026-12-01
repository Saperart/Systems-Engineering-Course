// Package postgres translates identity operations into sqlc queries.
package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/port"
	store "github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/db"
)

type Repository struct {
	db      *sql.DB
	queries *store.Queries
}

var _ port.Repository = (*Repository)(nil)

func New(db *sql.DB) *Repository {
	return &Repository{
		db:      db,
		queries: store.New(db),
	}
}

func (r *Repository) CreateGuestWithSession(
	ctx context.Context,
	g entity.NewGuest,
	digest entity.TokenDigest,
) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, entity.ErrUnavailable
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)
	id, err := q.CreateGuest(ctx, store.CreateGuestParams{
		FullName:     g.Name,
		Email:        g.Email,
		PasswordHash: g.PasswordHash,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, entity.ErrAlreadyExists
		}
		return 0, entity.ErrInternal
	}

	if err = saveSession(ctx, q, entity.Principal{
		Role:      entity.Guest,
		AccountID: id,
	}, digest); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, entity.ErrUnavailable
	}
	return id, nil
}

func (r *Repository) FindAccount(
	ctx context.Context,
	role entity.Role,
	email string,
) (entity.Account, error) {
	switch role {
	case entity.Representative:
		a, err := r.queries.RepLogin(ctx, email)
		if err != nil {
			return entity.Account{}, entity.ErrUnauthenticated
		}
		return entity.Account{
			Principal: entity.Principal{
				Role:      role,
				AccountID: a.RepID,
				HotelID:   a.HotelID,
				Name:      email,
			},
			PasswordHash: a.PasswordHash,
		}, nil
	case entity.Guest:
		a, err := r.queries.GuestLogin(ctx, email)
		if err != nil {
			return entity.Account{}, entity.ErrUnauthenticated
		}
		return entity.Account{
			Principal: entity.Principal{
				Role:      role,
				AccountID: a.GuestID,
				Name:      a.FullName,
			},
			PasswordHash: a.PasswordHash,
		}, nil
	default:
		return entity.Account{}, entity.ErrInvalidArgument
	}
}

func (r *Repository) SaveSession(
	ctx context.Context,
	p entity.Principal,
	digest entity.TokenDigest,
) error {
	return saveSession(ctx, r.queries, p, digest)
}

func saveSession(
	ctx context.Context,
	q *store.Queries,
	p entity.Principal,
	digest entity.TokenDigest,
) error {
	args := store.SaveSessionParams{Digest: digest[:]}
	id := sql.NullInt64{
		Int64: p.AccountID,
		Valid: true,
	}
	switch p.Role {
	case entity.Guest:
		args.GuestID = id
	case entity.Representative:
		args.RepID = id
	default:
		return entity.ErrInternal
	}
	if err := q.SaveSession(ctx, args); err != nil {
		return entity.ErrInternal
	}
	return nil
}

func (r *Repository) LookupSession(
	ctx context.Context,
	digest entity.TokenDigest,
) (entity.Principal, error) {
	row, err := r.queries.LookupSession(ctx, digest[:])
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Principal{}, entity.ErrUnauthenticated
	}
	if err != nil {
		return entity.Principal{}, entity.ErrUnavailable
	}

	role := entity.Guest
	if row.HotelID != 0 {
		role = entity.Representative
	}
	return entity.Principal{
		Role:      role,
		AccountID: row.AccountID,
		HotelID:   row.HotelID,
		Name:      row.Name,
	}, nil
}

func (r *Repository) DeleteSession(ctx context.Context, digest entity.TokenDigest) error {
	if err := r.queries.DeleteSession(ctx, digest[:]); err != nil {
		return entity.ErrInternal
	}
	return nil
}
