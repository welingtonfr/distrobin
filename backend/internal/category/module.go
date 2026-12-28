package category

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Controller *Controller
	Service    *Service
}

func NewModule(pool *pgxpool.Pool) *Module {
	service := NewService(NewPostgresStore(pool))
	return &Module{Controller: NewController(service), Service: service}
}
