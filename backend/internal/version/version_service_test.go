package version

import (
	"context"
	"testing"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type fakeStore struct {
	Store
	saved  Version
	err    error
	policy release.Policy
}

func (f *fakeStore) Create(_ context.Context, v Version) error { f.saved = v; return f.err }
func (f *fakeStore) MarkUploaded(_ context.Context, v Version) error {
	f.saved = v
	f.saved.Status = Waiting
	return nil
}
func (f *fakeStore) Policy(context.Context, uuid.UUID) (release.Policy, error) {
	return f.policy, nil
}
func (f *fakeStore) Find(context.Context, uuid.UUID) (Version, error) { return f.saved, nil }

type fakeFiles struct {
	Files
	size    int64
	copyErr error
	removed []string
}

func (f *fakeFiles) UploadURL(_ context.Context, key string) (string, error) { return key, nil }
func (f *fakeFiles) Copy(context.Context, string, string) (int64, error)     { return f.size, f.copyErr }
func (f *fakeFiles) Remove(_ context.Context, key string) error {
	f.removed = append(f.removed, key)
	return nil
}
func (f *fakeFiles) SHA256(context.Context, string) (string, error) { return "abc", nil }

func TestUpdatePackageRules(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{policy: release.Policy{Enabled: true}}
	service := NewService(store, &fakeFiles{size: 1}, store, nil)

	if _, _, err := service.Create(ctx, Version{Tag: "latest", Platform: platform.Linux, Filename: "a"}); err != ErrNotSemver {
		t.Errorf("accepted a tag that is not semver: %v", err)
	}
	v, _, err := service.Create(ctx, Version{Tag: "1.0.0", Platform: platform.Linux, Filename: "a"})
	if err != nil || v.Arch != platform.Universal {
		t.Fatalf("create: %+v %v", v, err)
	}
	for name, want := range map[string]string{"app.AppImage": "appimage", `C:\dir\setup.EXE`: "exe", "a": "", "a.b c": "", "x.tar.gz": "gz"} {
		if got := formatOf(name); got != want {
			t.Errorf("formatOf(%q) = %q, want %q", name, got, want)
		}
	}
	if _, err := service.Complete(ctx, v.ID, "forged"); err != ErrInvalidSignature {
		t.Errorf("accepted a forged signature: %v", err)
	}
	done, err := service.Complete(ctx, v.ID, "")
	if err != nil || done.SHA256 != "abc" || done.Size != 1 {
		t.Errorf("hash was not stored: %+v %v", done, err)
	}
}

func TestPaginate(t *testing.T) {
	rows := []Version{{Tag: "3"}, {Tag: "2"}, {Tag: "2"}, {Tag: "1"}}
	for i := range rows {
		rows[i].ID = uuid.New()
	}
	page := paginate(rows, 2)
	if len(page.Items) != 3 || page.Next != rows[2].ID.String() {
		t.Errorf("cut a tag or lost the cursor: %d items, next %q", len(page.Items), page.Next)
	}
	if last := paginate(rows, 3); len(last.Items) != 4 || last.Next != "" {
		t.Errorf("last page: %d items, next %q", len(last.Items), last.Next)
	}
}

func TestUploadFlow(t *testing.T) {
	ctx := context.Background()
	store, files := &fakeStore{}, &fakeFiles{copyErr: storage.ErrNotFound}
	service := NewService(store, files, store, nil)
	input := Version{Tag: "1.0", Platform: platform.Linux, Filename: `..\..\app.bin`}

	v, link, err := service.Create(ctx, input)
	if err != nil || v.Filename != "app.bin" || v.Status != Uploading || link != v.StoragePath {
		t.Fatalf("create: %+v %v", v, err)
	}
	if _, err := service.Find(ctx, v.ID, true); err != ErrNotFound {
		t.Errorf("pendente visível: %v", err)
	}
	if _, err := service.SetStatus(ctx, v.ID, Waiting); err != ErrInvalidTransition {
		t.Errorf("saiu de uploading sem arquivo: %v", err)
	}
	if _, err := service.Complete(ctx, v.ID, ""); err != ErrNoFile {
		t.Errorf("sem arquivo: %v", err)
	}
	files.copyErr, files.size = nil, maxSize+1
	if _, err := service.Complete(ctx, v.ID, ""); err != ErrTooLarge {
		t.Errorf("grande demais: %v", err)
	}
	files.size = 1
	done, err := service.Complete(ctx, v.ID, "")
	if err != nil || done.Status != Waiting || done.StoragePath == link {
		t.Fatalf("complete: %+v %v", done, err)
	}
	if _, err := service.Complete(ctx, v.ID, ""); err != ErrInvalidTransition {
		t.Errorf("confirmou duas vezes: %v", err)
	}

	input.Platform = "amiga"
	if _, _, err := service.Create(ctx, input); err != ErrInvalidInput {
		t.Errorf("plataforma inválida: %v", err)
	}
}

func (f *fakeStore) SetStable(_ context.Context, _ Version, stable bool) error {
	f.saved.Stable = stable
	return nil
}

func TestStableNeedsApproval(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{saved: Version{Status: Waiting}}
	service := NewService(store, &fakeFiles{}, store, nil)

	if _, err := service.SetStable(ctx, uuid.New(), true); err != ErrNotApproved {
		t.Errorf("marked a version that is not approved: %v", err)
	}
	store.saved.Status = Approved
	v, err := service.SetStable(ctx, uuid.New(), true)
	if err != nil || !v.Stable {
		t.Errorf("did not mark: %+v %v", v, err)
	}
	store.saved.Status = Expired
	if v, err = service.SetStable(ctx, uuid.New(), false); err != nil || v.Stable {
		t.Errorf("did not unmark: %+v %v", v, err)
	}
}
