package publishkey

import (
	"strings"
	"testing"
	"time"
)

func TestNewKey(t *testing.T) {
	cases := []struct {
		name  string
		key   Key
		days  int
		never bool
		ok    bool
	}{
		{"valid", Key{Name: "ci"}, 90, false, true},
		{"never expires ignores days", Key{Name: "ci"}, 0, true, true},
		{"zero days without never", Key{Name: "ci"}, 0, false, false},
		{"too many days", Key{Name: "ci"}, 366, false, false},
		{"negative days", Key{Name: "ci"}, -1, false, false},
		{"blank name", Key{Name: "  "}, 30, false, false},
		{"long name", Key{Name: strings.Repeat("a", 61)}, 30, false, false},
	}
	for _, c := range cases {
		key, secret, err := newKey(c.key, c.days, c.never)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v", c.name, err)
			continue
		}
		if !c.ok {
			continue
		}
		if !wellFormed(secret) {
			t.Errorf("%s: malformed secret", c.name)
		}
		if c.never && key.ExpiresAt != nil {
			t.Errorf("%s: expires at %v", c.name, key.ExpiresAt)
		}
		if !c.never && (key.ExpiresAt == nil || key.ExpiresAt.Before(time.Now())) {
			t.Errorf("%s: expiry = %v", c.name, key.ExpiresAt)
		}
	}
}
