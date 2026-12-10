package pkg

import (
	"time"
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
