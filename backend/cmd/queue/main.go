package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return errors.New("usage: queue api|worker|migrate")
	}
	mode := os.Args[1]
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return errors.New("invalid DATABASE_URL")
	}
	defer db.Close()
	db.SetMaxOpenConns(5)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var workers sync.WaitGroup
	defer func() {
		stop()
		workers.Wait()
	}()
	mux := healthRoutes(db)
	switch mode {
	case "migrate":
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, schema); err != nil {
			return fmt.Errorf("migration failed: %s", dbError(err))
		}
		log.Print("migration complete")
		return nil
	case "api":
		mux.HandleFunc("/api/jobs", jobsHandler(db))
	case "worker":
		interval, err := time.ParseDuration(env("WORKER_INTERVAL", "3s"))
		if err != nil || interval <= 0 {
			return errors.New("WORKER_INTERVAL must be a positive duration such as 3s")
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			work(ctx, db, interval)
		}()
	default:
		return errors.New("usage: queue api|worker|migrate")
	}

	srv := &http.Server{
		Addr:              env("HTTP_ADDR", ":8080"),
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	failed := make(chan error, 1)
	go func() {
		log.Printf("%s listening on %s", mode, srv.Addr)
		failed <- srv.ListenAndServe()
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		log.Printf("stopping %s", mode)
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Ошибка драйвера может содержать строку подключения или данные пользователя.
func dbError(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return "SQLSTATE " + pg.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "check database connection and configuration"
}
