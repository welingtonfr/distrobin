package main

import (
	"cmp"
	"errors"
	"fmt"
	"time"

	"github.com/welingtonfr/distrobin/internal/auth"
	"github.com/welingtonfr/distrobin/internal/update"
)

type config struct {
	databaseURL   string
	port          string
	staticDir     string
	embedders     []string
	sessionSecret []byte
	embedSecret   []byte
	issuer        *auth.Issuer
	ipHeader      string
	updateTTL     time.Duration
}

func loadConfig(getenv func(string) string) (config, error) {
	c := config{
		databaseURL:   getenv("DATABASE_URL"),
		port:          cmp.Or(getenv("PORT"), "8080"),
		staticDir:     getenv("STATIC_DIR"),
		sessionSecret: []byte(getenv("JWT_SECRET")),
		ipHeader:      getenv("CLIENT_IP_HEADER"),
	}
	if c.databaseURL == "" {
		return c, errors.New("DATABASE_URL não definida")
	}
	var err error
	if c.issuer, err = auth.NewIssuer(getenv("JWT_SECRET"), 8*time.Hour); err != nil {
		return c, fmt.Errorf("JWT_SECRET: %w", err)
	}
	if c.updateTTL, err = update.CacheTTL(getenv("UPDATE_CACHE_TTL")); err != nil {
		return c, err
	}
	if c.embedSecret, err = embedKey(getenv("EMBED_SECRET"), getenv("JWT_SECRET")); err != nil {
		return c, err
	}
	if c.staticDir != "" {
		if c.embedders, err = embedOrigins(getenv("EMBED_ORIGINS")); err != nil {
			return c, fmt.Errorf("EMBED_ORIGINS: %w", err)
		}
	}
	return c, nil
}
