package pkg

import (
	"strings"
	"testing"
	"uuid"
)

func TestNewPackage(t *testing.T) {
	category, zero := uuid.NewV7(), uuid.Nil()
	for _, c := range []struct {
		name        string
		description string
		category    *uuid.UUID
		want        error
	}{
		{" app ", "", &category, nil},
		{"app", "", nil, nil},
		{"app", "  about the app  ", nil, nil},
		{"app", strings.Repeat("é", 2000), nil, nil},
		{"  ", "", &category, ErrInvalidName},
		{strings.Repeat("a", 101), "", &category, ErrInvalidName},
		{"app", strings.Repeat("é", 2001), nil, ErrInvalidDescription},
		{"app", "", &zero, ErrInvalidCategory},
	} {
		if _, err := newPackage(uuid.NewV7(), c.name, c.description, c.category); err != c.want {
			t.Errorf("%q: %v, esperado %v", c.name, err, c.want)
		}
	}
}
