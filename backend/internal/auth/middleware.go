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

func CurrentUser(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userKey{}).(User)
	return user, ok
}

func (m *Middleware) Require(next http.HandlerFunc, roles ...Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			failure.Write(w, r, failure.Unauthenticated)
			return
		}
		user, err := m.service.Me(r.Context(), cookie.Value)
		if err != nil {
			failure.Write(w, r, err)
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, user.Role) {
			failure.Write(w, r, failure.Forbidden)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	}
}
