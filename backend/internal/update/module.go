package update

import (
	"cmp"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultCacheTTL = 5 * time.Minute

func CacheTTL(value string) (time.Duration, error) {
	ttl, err := time.ParseDuration(cmp.Or(value, defaultCacheTTL.String()))
	if err != nil || ttl < 0 {
		return 0, fmt.Errorf("UPDATE_CACHE_TTL inválido %q: use algo como 5m, 30s ou 0", value)
	}
	return ttl, nil
}

type Module struct {
	Controller *Controller
}

func NewModule(pool *pgxpool.Pool, releases Releases, files Files, cacheTTL time.Duration) *Module {
	store := newCachedStore(struct {
		Policies
		Releases
	}{NewPostgresStore(pool), releases}, cacheTTL)
	return &Module{Controller: NewController(NewService(store, files))}
}
