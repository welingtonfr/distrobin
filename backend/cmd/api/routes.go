package main

import (
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/auth"
	"github.com/welingtonfr/distrobin/internal/catalog"
	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/core/ratelimit"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/settings"
	"github.com/welingtonfr/distrobin/internal/publishkey"
	"github.com/welingtonfr/distrobin/internal/update"
	"github.com/welingtonfr/distrobin/internal/version"
)

func registerRoutes(mux *http.ServeMux, pool *pgxpool.Pool, issuer *auth.Issuer, files *storage.S3) error {
	authModule, err := auth.NewModule(pool, issuer)
	if err != nil {
		return err
	}
	categories := category.NewModule(pool).Controller
	packages := pkg.NewModule(pool, files).Controller
	versions := version.NewModule(pool, files, []byte(os.Getenv("JWT_SECRET"))).Controller

	ipHeader := os.Getenv("CLIENT_IP_HEADER")
	logins := ratelimit.New(20, time.Minute, ipHeader)
	updateChecks := ratelimit.New(120, time.Minute, ipHeader)

	mux.HandleFunc("POST /auth/login", logins.Limit(authModule.Controller.Login))
	mux.HandleFunc("POST /auth/logout", authModule.Controller.Logout)
	mux.HandleFunc("GET /auth/me", authModule.Middleware.Require(authModule.Controller.Me))

	guest := func(h http.HandlerFunc) http.HandlerFunc { return authModule.Middleware.Require(h) }
	testers := func(h http.HandlerFunc) http.HandlerFunc {
		return authModule.Middleware.Require(h, auth.Tester, auth.Admin, auth.Superadmin)
	}
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return authModule.Middleware.Require(h, auth.Admin, auth.Superadmin)
	}

	mux.HandleFunc("POST /auth/register", admin(authModule.Controller.Register))
	mux.HandleFunc("GET /users", admin(authModule.Controller.ListUsers))
	mux.HandleFunc("PATCH /users/{id}/role", admin(authModule.Controller.SetRole))
	mux.HandleFunc("PUT /auth/password", logins.Limit(guest(authModule.Controller.ChangePassword)))

	brand := settings.NewModule(pool, files).Controller
	superadmin := func(h http.HandlerFunc) http.HandlerFunc {
		return authModule.Middleware.Require(h, auth.Superadmin)
	}
	// leitura pública: a tela de login precisa da marca
	mux.HandleFunc("GET /settings", brand.Get)
	mux.HandleFunc("GET /settings/logo", brand.Logo)
	mux.HandleFunc("DELETE /users/{id}", superadmin(authModule.Controller.DeleteUser))
	mux.HandleFunc("PUT /settings", superadmin(brand.Update))
	mux.HandleFunc("POST /settings/logo/upload", superadmin(brand.LogoUpload))
	mux.HandleFunc("POST /settings/logo/complete", superadmin(brand.LogoComplete))
	mux.HandleFunc("DELETE /settings/logo", superadmin(brand.LogoRemove))

	mux.HandleFunc("GET /categories", guest(categories.List))
	mux.HandleFunc("GET /categories/{id}", guest(categories.Find))
	mux.HandleFunc("POST /categories", admin(categories.Create))
	mux.HandleFunc("PUT /categories/{id}", admin(categories.Update))
	mux.HandleFunc("DELETE /categories/{id}", admin(categories.Delete))

	mux.HandleFunc("GET /packages", guest(packages.List))
	mux.HandleFunc("GET /packages/{id}", guest(packages.Find))
	mux.HandleFunc("POST /packages", admin(packages.Create))
	mux.HandleFunc("PUT /packages/{id}", admin(packages.Update))
	mux.HandleFunc("DELETE /packages/{id}", admin(packages.Delete))

	mux.HandleFunc("GET /packages/{id}/logo", guest(packages.Logo))
	mux.HandleFunc("POST /packages/{id}/logo/upload", admin(packages.LogoUpload))
	mux.HandleFunc("POST /packages/{id}/logo/complete", admin(packages.LogoComplete))

	mux.HandleFunc("GET /packages/{id}/versions", guest(versions.List))
	mux.HandleFunc("GET /packages/{id}/versions/highlights", guest(versions.Highlights))
	mux.HandleFunc("POST /packages/{id}/versions", testers(versions.Create))
	mux.HandleFunc("POST /versions/{id}/complete", testers(versions.Complete))
	mux.HandleFunc("GET /versions/{id}", guest(versions.Find))
	mux.HandleFunc("GET /versions/{id}/download", guest(versions.Download))
	mux.HandleFunc("POST /versions/{id}/share", guest(versions.Share))
	mux.HandleFunc("GET /share/{code}", updateChecks.Limit(versions.Shared))
	mux.HandleFunc("PUT /versions/{id}", testers(versions.Update))
	mux.HandleFunc("PATCH /versions/{id}/status", testers(versions.SetStatus))
	mux.HandleFunc("PUT /versions/{id}/stable", testers(versions.SetStable))
	mux.HandleFunc("DELETE /versions/{id}", admin(versions.Delete))

	cacheTTL, err := update.CacheTTL(os.Getenv("UPDATE_CACHE_TTL"))
	if err != nil {
		return err
	}
	updates := update.NewModule(pool, files, cacheTTL).Controller
	mux.HandleFunc("GET /updates/{identifier}", updateChecks.Limit(updates.Check))
	mux.HandleFunc("PUT /packages/{id}/updates", admin(updates.SavePolicy))

	embedSecret, err := embedKey(os.Getenv("EMBED_SECRET"), os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	embed := catalog.NewModule(pool, files, embedSecret).Controller
	visitors := ratelimit.New(600, time.Minute, ipHeader)
	visitor := func(h http.HandlerFunc) http.HandlerFunc { return visitors.Limit(embed.Guard(h)) }
	mux.HandleFunc("GET /embed/packages", visitor(embed.Packages))
	mux.HandleFunc("GET /embed/packages/{id}", visitor(embed.Package))
	mux.HandleFunc("GET /embed/packages/{id}/logo", visitor(embed.Logo))
	mux.HandleFunc("GET /embed/packages/{id}/versions", visitor(embed.Builds))
	mux.HandleFunc("GET /embed/versions/{id}/download", visitor(embed.Download))

	keys := publishkey.NewModule(pool).Controller
	mux.HandleFunc("GET /packages/{id}/keys", admin(keys.List))
	mux.HandleFunc("POST /packages/{id}/keys", admin(keys.Create))
	mux.HandleFunc("DELETE /keys/{id}", admin(keys.Revoke))
	// pipelines: autenticação por chave de publicação, só para enviar versões
	mux.HandleFunc("POST /publish/versions", keys.Require(versions.Publish))
	mux.HandleFunc("POST /publish/versions/{id}/complete", keys.Require(versions.PublishComplete))

	return nil
}
