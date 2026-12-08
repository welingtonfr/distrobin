package pkg

import (
	"strings"
	"testing"
	"uuid"
)

func TestNewPackage(t *testing.T) {
	category, zero := uuid.NewV7(), uuid.Nil()
	for _, c := range []struct {
		name     string
		category *uuid.UUID
		want     error
	}{
		{" app ", &category, nil},
		{"app", nil, nil},
		{"  ", &category, ErrInvalidName},
		{strings.Repeat("a", 101), &category, ErrInvalidName},
		{"app", &zero, ErrInvalidCategory},
	} {
		if _, err := newPackage(uuid.NewV7(), c.name, c.category); err != c.want {
			t.Errorf("%q: %v, esperado %v", c.name, err, c.want)
		}
	}
}
