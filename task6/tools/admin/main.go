// Command admin applies schema migrations or provisions a hotel's representative.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"

	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/config"
	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 || (os.Args[1] != "migrate" && os.Args[1] != "provision") {
		return errors.New("usage: admin migrate | provision")
	}
	db, err := database.Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()

	switch os.Args[1] {
	case "migrate":
		if err := goose.SetDialect("postgres"); err != nil {
			return err
		}
		return goose.Up(db, config.Env("MIGRATIONS", "migrations"))
	default:
		return provision(db)
	}
}

func provision(db *sql.DB) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("REP_EMAIL")))
	p := os.Getenv("REP_PASSWORD")
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || len(email) > 254 || len(p) < 12 || len(p) > 72 {
		return errors.New("set a valid REP_EMAIL and REP_PASSWORD of 12–72 bytes")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var hotel int64
	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO hotel (name, city, address, time_zone)
		 VALUES ($1, $2, $3, $4)
		 RETURNING hotel_id`,
		config.Env("HOTEL_NAME", "Новая гостиница"),
		config.Env("HOTEL_CITY", "Казань"),
		config.Env("HOTEL_ADDRESS", "Адрес не опубликован"),
		config.Env("HOTEL_ZONE", "Europe/Moscow"),
	).Scan(&hotel)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO hotel_rep (hotel_id, email, password_hash)
		 VALUES ($1, $2, $3)`,
		hotel,
		email,
		string(h),
	)
	if err != nil {
		return err
	}
	return tx.Commit()
}
