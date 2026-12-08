package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/osmai4603-collab/sales_backend/configs"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/server"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	httpServer := server.New(server.Config{
		Addr:              cfg.Addr,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		DrainDelay:        cfg.DrainDelay,
		ShutdownTimeout:   cfg.ShutdownTimeout,
	}, pool.Ping, func(next http.Handler) http.Handler {
		return security.JWTClaimsMiddleware(next, []byte(cfg.JWTSecret))
	})

	log.Printf("sales backend API listening on %s", cfg.Addr)
	if err := httpServer.RunUntilSignal(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
