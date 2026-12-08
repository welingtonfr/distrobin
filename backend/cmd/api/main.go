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

	mux := http.NewServeMux()
	if err := registerRoutes(mux, pool, issuer, files); err != nil {
		log.Fatalf("rotas: %v", err)
	}

	port := cmp.Or(os.Getenv("PORT"), "8080")
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           http.NewCrossOriginProtection().Handler(mux),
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
