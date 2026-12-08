package version

import (
	"context"
	"testing"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/platform"
	"github.com/welingtonfr/distrobin/internal/token"
)

type publishStore struct {
	Store
	saved *Version
}

func (p *publishStore) Create(_ context.Context, v Version) error {
	if p.saved != nil {
		return ErrTagTaken
	}
	p.saved = &v
	return nil
}
func (p *publishStore) Find(context.Context, uuid.UUID) (Version, error) { return *p.saved, nil }
func (p *publishStore) FindByTag(context.Context, uuid.UUID, platform.Platform, string) (Version, error) {
	return *p.saved, nil
}
func (p *publishStore) Resume(_ context.Context, v Version) error { p.saved = &v; return nil }
func (p *publishStore) MarkUploaded(_ context.Context, _ uuid.UUID, path string) error {
	p.saved.StoragePath, p.saved.Status = path, Waiting
	return nil
}
func (p *publishStore) UpdateStatus(_ context.Context, _ uuid.UUID, _, to Status) error {
	p.saved.Status = to
	return nil
}

func TestPublish(t *testing.T) {
	ctx := context.Background()
	for _, auto := range []bool{false, true} {
		store := &publishStore{}
		service := NewService(store, &fakeFiles{size: 1})
		key := token.Token{ID: uuid.NewV7(), PackageID: uuid.NewV7(), AutoApprove: auto}
		input := Version{Tag: "1", Platform: platform.Linux, Filename: "a", PackageID: key.PackageID, TokenID: key.ID.String()}

		first, oldLink, err := service.Publish(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		again, newLink, err := service.Publish(ctx, input)
		if err != nil || again.ID != first.ID || newLink == oldLink {
			t.Fatalf("retomar: %v %q %q", err, oldLink, newLink)
		}
		other := key
		other.ID = uuid.NewV7()
		if _, err := service.CompletePublish(ctx, first.ID, other); err != ErrNotFound {
			t.Errorf("outro token confirmou: %v", err)
		}
		done, err := service.CompletePublish(ctx, first.ID, key)
		want := map[bool]Status{false: Waiting, true: Approved}[auto]
		if err != nil || done.Status != want {
			t.Errorf("auto=%v: %v %v", auto, done.Status, err)
		}
		if _, _, err := service.Publish(ctx, input); err != ErrTagTaken {
			t.Errorf("tag concluída foi sobrescrita: %v", err)
		}
	}

	store := &publishStore{saved: &Version{Status: Uploading}}
	service := NewService(store, &fakeFiles{})
	if _, _, err := service.Publish(ctx, Version{Tag: "1", Platform: platform.Linux, Filename: "a", TokenID: "x"}); err != ErrTagTaken {
		t.Errorf("tomou envio de pessoa: %v", err)
	}
}
