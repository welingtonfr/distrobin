package auth

import (
	"context"
	"net/http"
	"slices"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

type Middleware struct {
	service *Service
}

func NewMiddleware(service *Service) *Middleware {
	return &Middleware{service: service}
}

type userKey struct{}

// CurrentUser devolve o usuário logado em rotas protegidas por Require.
func CurrentUser(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userKey{}).(User)
	return user, ok
}

// Require exige login e, se houver papéis listados, um deles.
// O usuário vem do banco, então rebaixar alguém vale na hora.
func (m *Middleware) Require(next http.HandlerFunc, roles ...Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			fail(w, ErrUnauthenticated)
			return
		}
		user, err := m.service.Me(r.Context(), cookie.Value)
		if err != nil {
			fail(w, err)
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, user.Role) {
			failure.Write(w, http.StatusForbidden, failure.Forbidden)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	}
}
