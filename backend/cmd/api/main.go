package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/auth"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}

	files, err := storage.FromEnv(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		log.Fatalf("configurar banco: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("conectar ao banco: %v", err)
	}
	if err := migrations.Up(pool); err != nil {
		log.Fatalf("aplicar migrações: %v", err)
	}
	if err := createFirstAdmin(ctx, pool); err != nil {
		log.Fatalf("criar superadmin (ADMIN_NAME, ADMIN_EMAIL, ADMIN_PASSWORD): %v", err)
	}

	mux := http.NewServeMux()
	if err := registerRoutes(mux, pool, files, cfg); err != nil {
		log.Fatalf("rotas: %v", err)
	}

	var handler http.Handler = mux
	if cfg.staticDir != "" {
		handler = withWeb(mux, cfg.staticDir, cfg.embedders)
	}

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           http.NewCrossOriginProtection().Handler(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("encerrar servidor: %v", err)
		}
	}()

	log.Print("backend ouvindo em :" + cfg.port)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("servidor: %v", err)
	}
	<-done
}

func createFirstAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		return nil
	}
	service, err := auth.NewService(auth.NewPostgresUsers(pool), nil)
	if err != nil {
		return err
	}
	created, err := service.Bootstrap(ctx, os.Getenv("ADMIN_NAME"), email, os.Getenv("ADMIN_PASSWORD"))
	if created {
		log.Print("superadmin criado")
	}
	return err
}
