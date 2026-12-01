// Package app composes the database adapter, identity use cases and RPC server.
package app

import (
	"context"
	"net"

	"google.golang.org/grpc"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/config"
	controller "github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/controller/grpc"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/repository/postgres"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/usecase"
	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/database"
	rpc "github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
)

func Run(ctx context.Context, cfg config.Config) error {
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	listener, err := net.Listen("tcp", cfg.RPCListen)
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpc.NewServer()
	rpc.RegisterIdentityServer(server, controller.New(usecase.New(postgres.New(db))))
	stop := context.AfterFunc(ctx, server.Stop)
	defer stop()
	err = server.Serve(listener)
	if ctx.Err() != nil {
		return nil
	}
	return err
}
