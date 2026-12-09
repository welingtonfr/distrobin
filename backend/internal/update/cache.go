package update

import (
	"context"
	"errors"
	"sync"
	"time"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
)

const maxCacheEntries = 10_000

type found struct {
	packageID uuid.UUID
	policy    release.Policy
	err       error
}

type approvedKey struct {
	packageID uuid.UUID
	platform  platform.Platform
}

type entry[V any] struct {
	value   V
	expires time.Time
}

type ttlCache[K comparable, V any] struct {
	ttl     time.Duration
	mu      sync.Mutex
	entries map[K]entry[V]
}

func (c *ttlCache[K, V]) get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	return e.value, ok && time.Now().Before(e.expires)
}

func (c *ttlCache[K, V]) put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil || len(c.entries) >= maxCacheEntries {
		c.entries = map[K]entry[V]{}
	}
	c.entries[key] = entry[V]{value: value, expires: time.Now().Add(c.ttl)}
}

func (c *ttlCache[K, V]) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = nil
}

type cachedStore struct {
	Store
	packages ttlCache[string, found]
	approved ttlCache[approvedKey, []Release]
}

func newCachedStore(store Store, ttl time.Duration) *cachedStore {
	return &cachedStore{
		Store:    store,
		packages: ttlCache[string, found]{ttl: ttl},
		approved: ttlCache[approvedKey, []Release]{ttl: ttl},
	}
}

func (s *cachedStore) Find(ctx context.Context, identifier string) (uuid.UUID, release.Policy, error) {
	if f, ok := s.packages.get(identifier); ok {
		return f.packageID, f.policy, f.err
	}
	packageID, policy, err := s.Store.Find(ctx, identifier)
	if err == nil || errors.Is(err, ErrUnavailable) {
		s.packages.put(identifier, found{packageID: packageID, policy: policy, err: err})
	}
	return packageID, policy, err
}

func (s *cachedStore) Approved(ctx context.Context, packageID uuid.UUID, p platform.Platform) ([]Release, error) {
	key := approvedKey{packageID: packageID, platform: p}
	if releases, ok := s.approved.get(key); ok {
		return releases, nil
	}
	releases, err := s.Store.Approved(ctx, packageID, p)
	if err == nil {
		s.approved.put(key, releases)
	}
	return releases, err
}

func (s *cachedStore) SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error {
	defer s.packages.clear()
	return s.Store.SavePolicy(ctx, packageID, policy)
}
