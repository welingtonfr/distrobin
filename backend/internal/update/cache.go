package update

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/cache"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
	"github.com/welingtonfr/distrobin/internal/version"
)

type found struct {
	packageID uuid.UUID
	policy    release.Policy
	err       error
}

type approvedKey struct {
	packageID uuid.UUID
	platform  platform.Platform
}

type cachedStore struct {
	Store
	packages *cache.TTL[string, found]
	approved *cache.TTL[approvedKey, []version.Version]
}

func newCachedStore(store Store, ttl time.Duration) *cachedStore {
	return &cachedStore{
		Store:    store,
		packages: cache.NewTTL[string, found](ttl),
		approved: cache.NewTTL[approvedKey, []version.Version](ttl),
	}
}

func (s *cachedStore) Find(ctx context.Context, identifier string) (uuid.UUID, release.Policy, error) {
	if f, ok := s.packages.Get(identifier); ok {
		return f.packageID, f.policy, f.err
	}
	packageID, policy, err := s.Store.Find(ctx, identifier)
	if err == nil || errors.Is(err, ErrUnavailable) {
		s.packages.Put(identifier, found{packageID: packageID, policy: policy, err: err})
	}
	return packageID, policy, err
}

func (s *cachedStore) Approved(ctx context.Context, packageID uuid.UUID, p platform.Platform) ([]version.Version, error) {
	key := approvedKey{packageID: packageID, platform: p}
	if releases, ok := s.approved.Get(key); ok {
		return releases, nil
	}
	releases, err := s.Store.Approved(ctx, packageID, p)
	if err == nil {
		s.approved.Put(key, releases)
	}
	return releases, err
}

func (s *cachedStore) SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error {
	defer s.packages.Clear()
	return s.Store.SavePolicy(ctx, packageID, policy)
}
