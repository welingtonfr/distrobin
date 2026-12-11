package publishkey

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool) *Module {
	return &Module{Controller: NewController(NewService(NewPostgresStore(pool)))}
}
