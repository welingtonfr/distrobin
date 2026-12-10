// Comando seed cria o primeiro superadmin, já que o cadastro pela API exige um admin.
package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/auth"
)

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("configurar banco: %v", err)
	}
	defer pool.Close()

	service, err := auth.NewService(auth.NewPostgresUsers(pool), nil)
	if err != nil {
		log.Fatal(err)
	}
	created, err := service.Bootstrap(ctx, os.Getenv("ADMIN_NAME"), os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"))
	if err != nil && !errors.Is(err, auth.ErrEmailTaken) {
		log.Fatalf("criar superadmin (ADMIN_NAME, ADMIN_EMAIL, ADMIN_PASSWORD): %v", err)
	}
	if created && err == nil {
		log.Print("superadmin criado")
		return
	}
	log.Print("já existem usuários, nada a fazer")
}
