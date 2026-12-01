package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/app"
	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, config.Load()); err != nil {
		log.Fatal(err)
	}
}
