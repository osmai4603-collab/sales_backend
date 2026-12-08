package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/osmai4603-collab/sales_backend/internal/platform/migrate"
)

func main() {
	if len(os.Args) != 1 {
		log.Fatal("usage: migrate")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := migrate.Run(ctx, os.Getenv("DATABASE_URL"), "migrations", os.Stdout); err != nil {
		log.Fatal(err)
	}
}
