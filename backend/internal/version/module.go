package version

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Controller *Controller
	Service    *Service
}

func NewModule(pool *pgxpool.Pool, files Files, policies Policies, secret []byte) *Module {
	service := NewService(NewPostgresStore(pool), files, policies, secret)
	return &Module{Controller: NewController(service), Service: service}
}
