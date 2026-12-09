package release

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"

	"golang.org/x/mod/semver"
)

type Policy struct {
	Enabled   bool   `json:"enabled"`
	PublicKey string `json:"publicKey"`
}

type Artifact struct {
	PackageID string
	Version   string
	Platform  string
	Arch      string
	SHA256    string
}

func (a Artifact) Message() []byte {
	return []byte(strings.Join([]string{"distrobin-update-v1", a.PackageID, a.Version, a.Platform, a.Arch, a.SHA256}, "\n") + "\n")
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
	if !ok {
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
