package version

import (
	"context"
	"testing"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type fakeStore struct {
	Store
	saved Version
	err   error
}

func (f *fakeStore) Create(_ context.Context, v Version) error { f.saved = v; return f.err }
func (f *fakeStore) MarkUploaded(_ context.Context, _ uuid.UUID, p string) error {
	f.saved.StoragePath, f.saved.Status = p, Waiting
	return nil
}
func (f *fakeStore) Find(context.Context, uuid.UUID) (Version, error) { return f.saved, nil }

type fakeFiles struct {
	Files
	size    int64
	copyErr error
}

func (f *fakeFiles) UploadURL(_ context.Context, key string) (string, error) { return key, nil }
func (f *fakeFiles) Copy(context.Context, string, string) (int64, error)     { return f.size, f.copyErr }
func (f *fakeFiles) Remove(context.Context, string) error                    { return nil }

func TestUploadFlow(t *testing.T) {
	ctx := context.Background()
	store, files := &fakeStore{}, &fakeFiles{copyErr: storage.ErrNotFound}
	service := NewService(store, files)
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
	if _, err := service.Complete(ctx, v.ID); err != ErrNoFile {
		t.Errorf("sem arquivo: %v", err)
	}
	files.copyErr, files.size = nil, maxSize+1
	if _, err := service.Complete(ctx, v.ID); err != ErrTooLarge {
		t.Errorf("grande demais: %v", err)
	}
	files.size = 1
	done, err := service.Complete(ctx, v.ID)
	if err != nil || done.Status != Waiting || done.StoragePath == link {
		t.Fatalf("complete: %+v %v", done, err)
	}
	if _, err := service.Complete(ctx, v.ID); err != ErrInvalidTransition {
		t.Errorf("confirmou duas vezes: %v", err)
	}

	input.Platform = "amiga"
	if _, _, err := service.Create(ctx, input); err != ErrInvalidInput {
		t.Errorf("plataforma inválida: %v", err)
	}
}
