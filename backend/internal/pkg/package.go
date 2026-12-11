package pkg

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

type Package struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	LogoPath    string     `json:"-"`
	HasLogo     bool       `json:"hasLogo"`
	CategoryID  *uuid.UUID `json:"categoryId"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	LatestTag   string     `json:"latestTag,omitempty"`

	UpdatesEnabled bool   `json:"updatesEnabled"`
	PublicKey      string `json:"publicKey"`
	Identifier     string `json:"identifier"`
}

const maxDescription = 2000

func newPackage(packageID uuid.UUID, name, description string, categoryID *uuid.UUID) (Package, error) {
	name, description = strings.TrimSpace(name), strings.TrimSpace(description)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Package{}, ErrInvalidName
	}
	if utf8.RuneCountInString(description) > maxDescription {
		return Package{}, ErrInvalidDescription
	}
	if categoryID != nil && *categoryID == uuid.Nil() {
		return Package{}, ErrInvalidCategory
	}
	return Package{ID: packageID, Name: name, Description: description, CategoryID: categoryID}, nil
}
