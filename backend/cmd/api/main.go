package main

import (
	"cmp"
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

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL não definida")
	}

	issuer, err := auth.NewIssuer(os.Getenv("JWT_SECRET"), 8*time.Hour)
	if err != nil {
		log.Fatalf("JWT_SECRET: %v", err)
	}

	files, err := storage.FromEnv(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.New(ctx, url)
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
	if err := registerRoutes(mux, pool, issuer, files); err != nil {
		log.Fatalf("rotas: %v", err)
	}

	var handler http.Handler = mux
	if dir := os.Getenv("STATIC_DIR"); dir != "" {
		embedders, err := embedOrigins(os.Getenv("EMBED_ORIGINS"))
		if err != nil {
			log.Fatalf("EMBED_ORIGINS: %v", err)
		}
		handler = withWeb(mux, dir, embedders)
	}

	port := cmp.Or(os.Getenv("PORT"), "8080")
	server := &http.Server{
		Addr:              ":" + port,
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

	log.Print("backend ouvindo em :" + port)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("servidor: %v", err)
	}
	// espera as requisições em andamento antes de fechar o pool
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
	if errors.Is(err, auth.ErrEmailTaken) {
		return nil
	}
	if created && err == nil {
		log.Print("superadmin criado")
	}
	return err
}
