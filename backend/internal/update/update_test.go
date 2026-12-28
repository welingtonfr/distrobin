package update

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"testing"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type fakeStore struct {
	Store
	policy   release.Policy
	releases []Release
}

func (f fakeStore) Find(context.Context, string) (uuid.UUID, release.Policy, error) {
	return uuid.NewV7(), f.policy, nil
}
func (f fakeStore) Approved(context.Context, uuid.UUID, platform.Platform) ([]Release, error) {
	return f.releases, nil
}

type fakeFiles struct{}

func (fakeFiles) DownloadURL(_ context.Context, key, _ string) (string, error) { return key, nil }

func TestCheck(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	key := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: encoded}))
	const identifier = "com.example.app"
	signed := func(version string, arch platform.Arch) Release {
		artifact := release.Artifact{Identifier: identifier, Version: version, Platform: "linux", Arch: string(arch), SHA256: "abc"}
		return Release{
			Version: version, Arch: arch, SHA256: "abc", StoragePath: version + "-" + string(arch),
			Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(private, artifact.Message())),
		}
	}
	tampered := signed("3.0.0", platform.X64)
	tampered.SHA256 = "other"

	cases := []struct {
		name     string
		current  string
		releases []Release
		version  string
		url      string
	}{
		{"compares numerically", "1.2.0", []Release{signed("1.9.0", platform.X64), signed("1.10.0", platform.X64)}, "1.10.0", "1.10.0-x64"},
		{"up to date", "2.0.0", []Release{signed("2.0.0", platform.X64)}, "", ""},
		{"ignores other arch", "1.0.0", []Release{signed("2.0.0", platform.ARM64)}, "", ""},
		{"prefers exact arch", "1.0.0", []Release{signed("2.0.0", platform.Universal), signed("2.0.0", platform.X64)}, "2.0.0", "2.0.0-x64"},
		{"stable skips prerelease", "1.0.0", []Release{signed("2.0.0-rc.1", platform.X64)}, "", ""},
		{"prerelease sees prerelease", "2.0.0-rc.1", []Release{signed("2.0.0-rc.2", platform.X64)}, "2.0.0-rc.2", "2.0.0-rc.2-x64"},
		{"unsigned only notifies", "1.0.0", []Release{{Version: "2.0.0", Arch: platform.X64, StoragePath: "p"}}, "2.0.0", ""},
		{"bad signature only notifies", "1.0.0", []Release{tampered}, "3.0.0", ""},
	}
	for _, c := range cases {
		service := NewService(fakeStore{policy: release.Policy{Enabled: true, PublicKey: key, Identifier: identifier}, releases: c.releases}, fakeFiles{})
		got, err := service.Check(context.Background(), Query{Identifier: identifier, Platform: platform.Linux, Arch: platform.X64, Current: c.current})
		if err != nil || got.Update != (c.version != "") || got.Version != c.version || got.URL != c.url {
			t.Errorf("%s: %+v %v", c.name, got, err)
		}
	}

	deb, appImage := signed("2.0.0", platform.X64), signed("2.0.0", platform.X64)
	deb.Format, appImage.Format = "deb", "appimage"
	deb.StoragePath, appImage.StoragePath = "deb", "appimage"
	formats := NewService(fakeStore{policy: release.Policy{Enabled: true, PublicKey: key, Identifier: identifier}, releases: []Release{deb, appImage}}, fakeFiles{})
	for format, url := range map[string]string{"appimage": "appimage", "deb": "deb", "rpm": ""} {
		got, err := formats.Check(context.Background(), Query{Identifier: identifier, Platform: platform.Linux, Arch: platform.X64, Format: format, Current: "1.0.0"})
		if err != nil || got.URL != url {
			t.Errorf("format %s: %+v %v", format, got, err)
		}
	}

	disabled := NewService(fakeStore{}, fakeFiles{})
	if _, err := disabled.Check(context.Background(), Query{}); err != ErrUnavailable {
		t.Errorf("disabled package: %v", err)
	}
	for _, invalid := range []string{"", "app", "com..app", "com.example/app"} {
		if err := disabled.SavePolicy(context.Background(), uuid.NewV7(), release.Policy{Enabled: true, Identifier: invalid}); err != ErrInvalidIdentifier {
			t.Errorf("accepted identifier %q: %v", invalid, err)
		}
	}
}

func TestStableWinsOverNewer(t *testing.T) {
	stable := Release{Version: "1.5.0", Arch: platform.Universal, Stable: true}
	newer := Release{Version: "2.0.0", Arch: platform.X64}
	for current, want := range map[string]string{"1.0.0": "1.5.0", "1.5.0": "", "1.8.0": ""} {
		got, _ := newestFor(Query{Arch: platform.X64, Current: current}, []Release{newer, stable})
		if got.Version != want {
			t.Errorf("from %s got %q, want %q", current, got.Version, want)
		}
	}
	got, _ := newestFor(Query{Arch: platform.ARM64, Current: "1.0.0"}, []Release{{Version: "1.2.0", Arch: platform.ARM64}, {Version: "1.1.0", Arch: platform.X64, Stable: true}})
	if got.Version != "1.2.0" {
		t.Errorf("a stable for another arch hid the update: %q", got.Version)
	}
}
