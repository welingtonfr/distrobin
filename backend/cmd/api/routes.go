package main

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/auth"
	"github.com/welingtonfr/distrobin/internal/catalog"
	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/core/ratelimit"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/publishkey"
	"github.com/welingtonfr/distrobin/internal/settings"
	"github.com/welingtonfr/distrobin/internal/update"
	"github.com/welingtonfr/distrobin/internal/version"
)

func registerRoutes(mux *http.ServeMux, pool *pgxpool.Pool, files *storage.S3, cfg config) error {
	authModule, err := auth.NewModule(pool, cfg.issuer)
	if err != nil {
		return err
	}
	categories := category.NewModule(pool)
	packages := pkg.NewModule(pool, files)
	policies := update.NewPostgresStore(pool)
	versions := version.NewModule(pool, files, policies, cfg.sessionSecret)

	logins := ratelimit.New(20, time.Minute, cfg.ipHeader)
	updateChecks := ratelimit.New(120, time.Minute, cfg.ipHeader)

	mux.HandleFunc("POST /auth/login", logins.Limit(authModule.Controller.Login))
	mux.HandleFunc("POST /auth/logout", authModule.Controller.Logout)
	mux.HandleFunc("GET /auth/me", authModule.Middleware.Require(authModule.Controller.Me))

	guest := func(h http.HandlerFunc) http.HandlerFunc { return authModule.Middleware.Require(h) }
	testers := func(h http.HandlerFunc) http.HandlerFunc {
		return authModule.Middleware.Require(h, auth.Testers...)
	}
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return authModule.Middleware.Require(h, auth.Admins...)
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

	mux.HandleFunc("GET /categories", guest(categories.Controller.List))
	mux.HandleFunc("GET /categories/{id}", guest(categories.Controller.Find))
	mux.HandleFunc("POST /categories", admin(categories.Controller.Create))
	mux.HandleFunc("PUT /categories/{id}", admin(categories.Controller.Update))
	mux.HandleFunc("DELETE /categories/{id}", admin(categories.Controller.Delete))

	mux.HandleFunc("GET /packages", guest(packages.Controller.List))
	mux.HandleFunc("GET /packages/{id}", guest(packages.Controller.Find))
	mux.HandleFunc("POST /packages", admin(packages.Controller.Create))
	mux.HandleFunc("PUT /packages/{id}", admin(packages.Controller.Update))
	mux.HandleFunc("DELETE /packages/{id}", admin(packages.Controller.Delete))

	mux.HandleFunc("GET /packages/{id}/logo", guest(packages.Controller.Logo))
	mux.HandleFunc("POST /packages/{id}/logo/upload", admin(packages.Controller.LogoUpload))
	mux.HandleFunc("POST /packages/{id}/logo/complete", admin(packages.Controller.LogoComplete))

	mux.HandleFunc("GET /packages/{id}/versions", guest(versions.Controller.List))
	mux.HandleFunc("GET /packages/{id}/versions/highlights", guest(versions.Controller.Highlights))
	mux.HandleFunc("POST /packages/{id}/versions", testers(versions.Controller.Create))
	mux.HandleFunc("POST /versions/{id}/complete", testers(versions.Controller.Complete))
	mux.HandleFunc("GET /versions/{id}", guest(versions.Controller.Find))
	mux.HandleFunc("GET /versions/{id}/download", guest(versions.Controller.Download))
	mux.HandleFunc("POST /versions/{id}/share", guest(versions.Controller.Share))
	mux.HandleFunc("GET /share/{code}", updateChecks.Limit(versions.Controller.Shared))
	mux.HandleFunc("PUT /versions/{id}", testers(versions.Controller.Update))
	mux.HandleFunc("PATCH /versions/{id}/status", testers(versions.Controller.SetStatus))
	mux.HandleFunc("PUT /versions/{id}/stable", testers(versions.Controller.SetStable))
	mux.HandleFunc("DELETE /versions/{id}", admin(versions.Controller.Delete))

	updates := update.NewModule(pool, version.NewPostgresStore(pool), files, cfg.updateTTL).Controller
	mux.HandleFunc("GET /updates/{identifier}", updateChecks.Limit(updates.Check))
	mux.HandleFunc("PUT /packages/{id}/updates", admin(updates.SavePolicy))

	embed := catalog.NewModule(packages.Service, categories.Service, versions.Service, cfg.embedSecret).Controller
	visitors := ratelimit.New(600, time.Minute, cfg.ipHeader)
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
	mux.HandleFunc("POST /publish/versions", keys.Require(versions.Controller.Publish))
	mux.HandleFunc("POST /publish/versions/{id}/complete", keys.Require(versions.Controller.PublishComplete))

	return nil
}
