package version

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool, files Files, secret []byte) *Module {
	service := NewService(NewPostgresStore(pool), files)
	service.shareKey = shareKey(secret)
	return &Module{Controller: NewController(service)}
}
