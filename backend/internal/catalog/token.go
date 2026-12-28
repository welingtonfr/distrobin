package catalog

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

const (
	audience    = "distrobin-embed"
	maxLifetime = 12 * time.Hour
)

var ErrToken = failure.New("embed_token_invalid", "the access token is missing, invalid or expired")

func validToken(secret []byte, token string) bool {
	claims := jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(audience), jwt.WithExpirationRequired())
	return err == nil && time.Until(claims.ExpiresAt.Time) <= maxLifetime
}

func (c *Controller) Guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case len(c.secret) == 0:
			failure.Write(w, http.StatusNotFound, ErrUnavailable)
		case !validToken(c.secret, r.URL.Query().Get("token")):
			failure.Write(w, http.StatusUnauthorized, ErrToken)
		default:
			next(w, r)
		}
	}
}
