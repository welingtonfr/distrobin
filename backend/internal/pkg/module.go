package pkg

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/logo"
)

type Module struct {
	Controller *Controller
	Service    *Service
}

func NewModule(pool *pgxpool.Pool, files logo.Files) *Module {
	service := NewService(NewPostgresStore(pool), files)
	return &Module{Controller: NewController(service), Service: service}
}
