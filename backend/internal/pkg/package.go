package pkg

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

type Package struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	LogoPath   string     `json:"-"`
	HasLogo    bool       `json:"hasLogo"`
	CategoryID *uuid.UUID `json:"categoryId"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	LatestTag  string     `json:"latestTag,omitempty"`

	UpdatesEnabled bool   `json:"updatesEnabled"`
	PublicKey      string `json:"publicKey"`
	Identifier     string `json:"identifier"`
}

func newPackage(packageID uuid.UUID, name string, categoryID *uuid.UUID) (Package, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Package{}, ErrInvalidName
	}
	if categoryID != nil && *categoryID == uuid.Nil() {
		return Package{}, ErrInvalidCategory
	}
	return Package{ID: packageID, Name: name, CategoryID: categoryID}, nil
}
