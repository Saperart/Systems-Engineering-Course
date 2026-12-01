package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := app.Run(ctx, app.FromEnv()); err != nil {
		log.Fatal(err)
	}
}
