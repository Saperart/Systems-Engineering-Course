// Package app wires the Stay HTTP frontend to PostgreSQL and the Identity RPC client.
package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/config"
	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/database"
	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
	identitygrpc "github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/adapter/identity/grpc"
	stayhttp "github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/controller/http"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/repository/postgres"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/booking"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/catalog"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

type Config struct {
	DatabaseURL, IdentityAddr, HTTPListen string
}

func FromEnv() Config {
	return Config{
		DatabaseURL:  config.Env("DATABASE_URL", ""),
		IdentityAddr: config.Env("IDENTITY_ADDR", "127.0.0.1:50051"),
		HTTPListen:   config.Env("HTTP_LISTEN", "127.0.0.1:8080"),
	}
}

func Run(ctx context.Context, c Config) error {
	db, err := database.Open(ctx, c.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	conn, err := grpc.NewClient(
		c.IdentityAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return err
	}
	defer conn.Close()

	repo := postgres.New(db)
	accounts := session.New(identitygrpc.New(rpc.NewIdentityClient(conn)))
	controller := stayhttp.Server{
		Accounts: accounts,
		Bookings: booking.New(repo),
		Offers:   catalog.NewSearch(repo),
		Hotel:    catalog.NewHotel(repo),
		Ping:     db.PingContext,
	}
	server := &http.Server{
		Addr:              c.HTTPListen,
		Handler:           controller.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stopped := make(chan error, 1)
	go func() {
		stopped <- server.ListenAndServe()
	}()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-stopped; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
