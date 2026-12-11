package version

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"testing"
	"time"
	"uuid"
)

func (f *fakeFiles) DownloadURL(_ context.Context, key, _ string) (string, error) { return key, nil }

func TestShare(t *testing.T) {
	ctx := context.Background()
	v := Version{ID: uuid.New(), Status: Approved, StoragePath: "versions/x/app.exe"}
	service := NewService(&fakeStore{saved: v}, &fakeFiles{})
	service.shareKey = shareKey([]byte("secret"))

	share, err := service.Share(ctx, v.ID, true)
	if err != nil || share.ExpiresAt.Before(time.Now().Add(shareTTL-time.Minute)) {
		t.Fatalf("share: %+v %v", share, err)
	}
	if link, err := service.SharedDownloadURL(ctx, share.Token); err != nil || link != v.StoragePath {
		t.Fatalf("shared download: %q %v", link, err)
	}

	raw, _ := base64.RawURLEncoding.DecodeString(share.Token)
	raw[0] ^= 1
	if _, err := service.SharedDownloadURL(ctx, base64.RawURLEncoding.EncodeToString(raw)); err != ErrNotFound {
		t.Errorf("accepted a tampered token: %v", err)
	}

	other := NewService(&fakeStore{saved: v}, &fakeFiles{})
	other.shareKey = shareKey([]byte("other"))
	if _, err := other.SharedDownloadURL(ctx, share.Token); err != ErrNotFound {
		t.Errorf("accepted a token signed with another key: %v", err)
	}

	payload := binary.BigEndian.AppendUint64(v.ID[:], uint64(time.Now().Add(-time.Second).Unix()))
	expired := base64.RawURLEncoding.EncodeToString(append(payload, service.shareMAC(payload)...))
	if _, err := service.SharedDownloadURL(ctx, expired); err != ErrNotFound {
		t.Errorf("accepted an expired token: %v", err)
	}
	if len(raw) != 16+8+sha256.Size {
		t.Errorf("token length = %d", len(raw))
	}
}

type deleteStore struct {
	fakeStore
	deleted bool
}

func (d *deleteStore) Delete(context.Context, uuid.UUID) error { d.deleted = true; return nil }

func TestDeleteRemovesFile(t *testing.T) {
	store := &deleteStore{fakeStore: fakeStore{saved: Version{ID: uuid.New(), StoragePath: "versions/x/app.exe"}}}
	files := &fakeFiles{}
	if err := NewService(store, files).Delete(context.Background(), store.saved.ID); err != nil {
		t.Fatal(err)
	}
	if !store.deleted || len(files.removed) != 1 || files.removed[0] != "versions/x/app.exe" {
		t.Errorf("deleted=%v removed=%v", store.deleted, files.removed)
	}
}
