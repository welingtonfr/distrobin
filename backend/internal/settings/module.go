package settings

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/logo"
)

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool, files logo.Files) *Module {
	return &Module{Controller: NewController(NewService(NewPostgresStore(pool), files))}
}
