package release

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

var ErrUnknownPackage = failure.New("unknown_package", "package does not exist", http.StatusBadRequest)

type Policy struct {
	Enabled    bool   `json:"enabled"`
	PublicKey  string `json:"publicKey"`
	Identifier string `json:"identifier"`
}

type Artifact struct {
	Identifier string
	Version    string
	Platform   string
	Arch       string
	SHA256     string
}

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)+$`)

func ValidIdentifier(identifier string) bool {
	return len(identifier) <= 155 && identifierPattern.MatchString(identifier)
}

func (a Artifact) Message() []byte {
	return []byte(strings.Join([]string{"distrobin-update-v1", a.Identifier, a.Version, a.Platform, a.Arch, a.SHA256}, "\n") + "\n")
}

func ParsePublicKey(text string) (ed25519.PublicKey, bool) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, false
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, false
	}
	key, ok := parsed.(ed25519.PublicKey)
	return key, ok
}

func Verify(publicKey string, artifact Artifact, signature string) bool {
	key, ok := ParsePublicKey(publicKey)
	if !ok || artifact.Identifier == "" {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(signature)
	return err == nil && ed25519.Verify(key, artifact.Message(), decoded)
}

func canonical(version string) string {
	return "v" + strings.TrimPrefix(version, "v")
}

func ValidVersion(version string) bool {
	return semver.IsValid(canonical(version))
}

func Compare(a, b string) int {
	return semver.Compare(canonical(a), canonical(b))
}

func Prerelease(version string) bool {
	return semver.Prerelease(canonical(version)) != ""
}
