// Package settings guarda a marca da instalação (white-label).
package settings

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Settings: campo vazio significa "usar o padrão do front".
type Settings struct {
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	LogoPath  string    `json:"-"`
	HasLogo   bool      `json:"hasLogo"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func cleanBrand(name, color string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 40 || (color != "" && !hexColor.MatchString(color)) {
		return "", ErrInvalidInput
	}
	return name, nil
}
