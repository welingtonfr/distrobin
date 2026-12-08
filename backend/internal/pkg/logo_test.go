package pkg

import (
	"context"
	"testing"
	"uuid"
)

type logoStore struct {
	Store
	saved Package
}

func (s *logoStore) Find(context.Context, uuid.UUID) (Package, error) { return s.saved, nil }
func (s *logoStore) SetLogo(_ context.Context, _ uuid.UUID, key string) error {
	s.saved.LogoPath = key
	return nil
}

type logoFiles struct {
	Files
	data []byte
}

func (f *logoFiles) Read(_ context.Context, _ string, limit int64) ([]byte, error) {
	return f.data[:min(int64(len(f.data)), limit)], nil
}
func (f *logoFiles) Write(context.Context, string, []byte, string) error { return nil }
func (f *logoFiles) Remove(context.Context, string) error                { return nil }

func TestCompleteLogo(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n")
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"png":    {png, nil},
		"svg":    {[]byte(`<svg onload="x()"/>`), ErrInvalidLogo},
		"grande": {append(png, make([]byte, maxLogo)...), ErrInvalidLogo},
	} {
		store := &logoStore{}
		_, err := NewService(store, &logoFiles{data: c.data}).CompleteLogo(context.Background(), uuid.NewV7())
		if err != c.want || (store.saved.LogoPath != "") != (c.want == nil) {
			t.Errorf("%s: %v, logo %q", name, err, store.saved.LogoPath)
		}
	}
}
