package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rollc/internal/auth"
	"rollc/internal/httpapi"
	"rollc/internal/store"
)

// defaultDBPath is relative to the server's working directory; *.sqlite is git-ignored.
const defaultDBPath = "data/rollc.sqlite"

func dbPath() string {
	if v := os.Getenv("DB_PATH"); v != "" {
		return v
	}
	return defaultDBPath
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := ":8080"
	if v := os.Getenv("PORT"); v != "" {
		addr = ":" + v
	}

	var bggApiKey = os.Getenv("BGG_API_TOKEN")
	var bggApiUrl = os.Getenv("BGG_API_HOST")

	if bggApiUrl == "" || bggApiKey == "" {
		log.Fatal("Board Game Geek integration not possible with provided config")
	}

	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:3000"
	}

	adminCfg, err := auth.LoadConfig(os.Getenv)
	if err != nil {
		return fmt.Errorf("admin config: %w", err)
	}
	log.Printf("admin config loaded (development=%v)", adminCfg.Development)

	openCtx, cancelOpen := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelOpen()
	path := dbPath()
	st, err := store.Open(openCtx, path)
	if err != nil {
		return fmt.Errorf("open store at %s: %w", path, err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			log.Printf("close store: %v", err)
		}
	}()
	log.Printf("database ready at %s", path)

	srv := &http.Server{
		Addr:         addr,
		Handler:      httpapi.NewRouter(allowedOrigin),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
