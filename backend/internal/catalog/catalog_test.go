package catalog

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"

	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/version"
)

type oneVersion struct {
	version.Store
	status version.Status
}

func (f oneVersion) Find(context.Context, uuid.UUID) (version.Version, error) {
	return version.Version{Status: f.status, StoragePath: "p"}, nil
}

type anyLink struct{ version.Files }

func (anyLink) DownloadURL(_ context.Context, key, _ string) (string, error) { return key, nil }

func TestDownloadNeedsApproval(t *testing.T) {
	for status, want := range map[version.Status]error{
		version.Waiting:  version.ErrNotFound,
		version.Expired:  version.ErrNotFound,
		version.Approved: nil,
	} {
		versions := version.NewService(oneVersion{status: status}, anyLink{}, nil, nil)
		service := &Service{versions: versions}
		if _, err := service.DownloadURL(context.Background(), uuid.New()); err != want {
			t.Errorf("%s: %v, want %v", status, err, want)
		}
	}
}

func TestToken(t *testing.T) {
	secret := []byte("0123456789012345678901234567890123456789")
	sign := func(key []byte, audience string, lifetime time.Duration) string {
		claims := jwt.RegisteredClaims{Audience: jwt.ClaimStrings{audience}}
		if lifetime != 0 {
			claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(lifetime))
		}
		signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	for name, c := range map[string]struct {
		token string
		want  bool
	}{
		"valid":          {sign(secret, audience, time.Hour), true},
		"expired":        {sign(secret, audience, -time.Minute), false},
		"no expiry":      {sign(secret, audience, 0), false},
		"too long":       {sign(secret, audience, 48*time.Hour), false},
		"other audience": {sign(secret, "other", time.Hour), false},
		"other secret":   {sign([]byte("another-secret-another-secret-123"), audience, time.Hour), false},
		"empty":          {"", false},
	} {
		if got := validToken(secret, c.token); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
func TestListedHidesPackagesWithoutApprovedVersion(t *testing.T) {
	desktop := category.Category{ID: uuid.New(), Name: "Desktop"}
	got := listed([]pkg.Package{
		{Name: "loose", LatestTag: "1"},
		{Name: "empty", CategoryID: &desktop.ID},
		{Name: "app", LatestTag: "2", CategoryID: &desktop.ID},
	}, []category.Category{desktop})
	if len(got) != 2 || got[0].Name != "app" || got[0].Category != "Desktop" || got[1].Name != "loose" {
		t.Errorf("listed: %+v", got)
	}
}
