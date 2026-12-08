package auth

import "github.com/jackc/pgx/v5/pgxpool"

// Module reúne o que o auth expõe, já com as dependências injetadas.
type Module struct {
	Controller *Controller
	Middleware *Middleware
}

func NewModule(pool *pgxpool.Pool, issuer *Issuer) (*Module, error) {
	service, err := NewService(NewPostgresUsers(pool), issuer)
	if err != nil {
		return nil, err
	}
	return &Module{Controller: NewController(service), Middleware: NewMiddleware(service)}, nil
}
