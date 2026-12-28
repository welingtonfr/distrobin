package update

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
	"github.com/welingtonfr/distrobin/internal/version"
)

type countingStore struct {
	Store
	finds, lists int
}

func (c *countingStore) Find(context.Context, string) (uuid.UUID, release.Policy, error) {
	c.finds++
	return uuid.UUID{}, release.Policy{}, ErrUnavailable
}

func (c *countingStore) Approved(context.Context, uuid.UUID, platform.Platform) ([]version.Version, error) {
	c.lists++
	return nil, nil
}

func (c *countingStore) SavePolicy(context.Context, uuid.UUID, release.Policy) error { return nil }

func TestCacheTTL(t *testing.T) {
	for value, expected := range map[string]time.Duration{"": 5 * time.Minute, "30s": 30 * time.Second, "0": 0} {
		if ttl, err := CacheTTL(value); err != nil || ttl != expected {
			t.Errorf("%q: %v %v", value, ttl, err)
		}
	}
	for _, value := range []string{"5", "-1s", "soon"} {
		if _, err := CacheTTL(value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}

func TestCachedStore(t *testing.T) {
	ctx := context.Background()
	inner := &countingStore{}
	store := newCachedStore(inner, time.Minute)
	for range 3 {
		if _, _, err := store.Find(ctx, "com.example.app"); err != ErrUnavailable {
			t.Fatal(err)
		}
		store.Approved(ctx, uuid.UUID{}, platform.Linux)
	}
	if inner.finds != 1 || inner.lists != 1 {
		t.Errorf("repeated queries reached the database: %d finds, %d lists", inner.finds, inner.lists)
	}
	store.SavePolicy(ctx, uuid.UUID{}, release.Policy{})
	store.Find(ctx, "com.example.app")
	if inner.finds != 2 {
		t.Error("saving the settings kept the old answer")
	}

	expired := newCachedStore(inner, 0)
	expired.Approved(ctx, uuid.UUID{}, platform.Linux)
	expired.Approved(ctx, uuid.UUID{}, platform.Linux)
	if inner.lists != 3 {
		t.Errorf("expired entry was reused: %d", inner.lists)
	}
}
