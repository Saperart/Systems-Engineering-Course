package postgres

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Translate data and integrity violations here so the HTTP layer does not depend on pgx.
func dataError(err error) error {
	var p *pgconn.PgError
	if errors.As(err, &p) && (strings.HasPrefix(p.Code, "22") || strings.HasPrefix(p.Code, "23")) {
		return entity.ErrFields
	}
	return err
}

func sqlState(err error, code string) bool {
	var p *pgconn.PgError
	return errors.As(err, &p) && p.Code == code
}
