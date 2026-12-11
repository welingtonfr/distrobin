package publishkey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
)

type Key struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	PackageID   uuid.UUID  `json:"packageId"`
	CreatedBy   uuid.UUID  `json:"createdBy"`
	AutoApprove bool       `json:"autoApprove"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	LastUsedAt  *time.Time `json:"lastUsedAt"`
}

const prefix = "dbp_"

func newKey(t Key, days int) (Key, string, error) {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 60 || days < 1 || days > 365 {
		return Key{}, "", ErrInvalidInput
	}
	t.ID = id.New()
	t.ExpiresAt = time.Now().AddDate(0, 0, days).UTC()
	return t, prefix + rand.Text() + rand.Text(), nil
}

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func wellFormed(secret string) bool {
	return strings.HasPrefix(secret, prefix)
}
