package version

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool, files Files) *Module {
	return &Module{Controller: NewController(NewService(NewPostgresStore(pool), files))}
}
