package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/leotankilevich/gin-jwt-api/internal/config"
	"github.com/leotankilevich/gin-jwt-api/internal/db"
	httpserver "github.com/leotankilevich/gin-jwt-api/internal/http"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var pool *pgxpool.Pool

	if cfg.DBDSN != "" {
		p, err := db.NewPool(ctx, cfg.DBDSN)

		if err != nil {
			log.Fatalf("database connection error: %v", err)
		}

		pool = p
		defer pool.Close()
	}

	router := httpserver.NewRouter(pool)

	server := &http.Server{
		Addr:    cfg.HttpAddr,
		Handler: router,
	}

	go func() {
		log.Printf("Starting server on port %s in %s environment", cfg.HttpAddr, cfg.Env)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	log.Printf("shutting down (timeout=%s)...", cfg.ShutdownTimeout)
	_ = server.Shutdown(shutdownCtx)

	time.Sleep(50 * time.Millisecond)
	log.Println("bye")
}
