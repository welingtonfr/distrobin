package catalog

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/version"
)

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool, files Files, secret []byte) *Module {
	service := &Service{
		packages:   pkg.NewPostgresStore(pool),
		categories: category.NewPostgresStore(pool),
		versions:   version.NewPostgresStore(pool),
		files:      files,
	}
	return &Module{Controller: &Controller{service: service, secret: secret}}
}
