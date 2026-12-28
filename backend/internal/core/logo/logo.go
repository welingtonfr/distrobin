package logo

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/storage"
)

const MaxSize = 1 << 20

var (
	ErrNoFile  = failure.New("logo_missing", "upload the image before confirming", http.StatusConflict)
	ErrInvalid = failure.New("invalid_logo", "the logo must be PNG, JPEG or WebP up to 1 MB", http.StatusBadRequest)
)

type Files interface {
	UploadURL(ctx context.Context, key string) (string, error)
	Read(ctx context.Context, key string, limit int64) ([]byte, error)
	Write(ctx context.Context, key string, data []byte, contentType string) error
	Remove(ctx context.Context, key string) error
	ViewURL(ctx context.Context, key string) (string, error)
}

type Save func(ctx context.Context, key string) error

func Complete(ctx context.Context, files Files, upload, key, previous string, save Save) error {
	if err := publish(ctx, files, upload, key); err != nil {
		return err
	}
	return Replace(ctx, files, previous, key, save)
}

func Replace(ctx context.Context, files Files, previous, key string, save Save) error {
	if err := save(ctx, key); err != nil {
		remove(ctx, files, key)
		return err
	}
	remove(ctx, files, previous)
	return nil
}

func publish(ctx context.Context, files Files, from, to string) error {
	data, err := files.Read(ctx, from, MaxSize+1)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNoFile
	}
	if err != nil {
		return err
	}
	contentType := http.DetectContentType(data)
	valid := contentType == "image/png" || contentType == "image/jpeg" || contentType == "image/webp"
	if len(data) > MaxSize || !valid {
		remove(ctx, files, from)
		return ErrInvalid
	}
	if err := files.Write(ctx, to, data, contentType); err != nil {
		return err
	}
	remove(ctx, files, from)
	return nil
}

func remove(ctx context.Context, files Files, key string) {
	if key == "" {
		return
	}
	if err := files.Remove(context.WithoutCancel(ctx), key); err != nil {
		log.Printf("remover %s: %v", key, err)
	}
}
