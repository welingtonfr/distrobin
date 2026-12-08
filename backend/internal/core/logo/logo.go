// Package logo valida e publica imagens de logo enviadas por link assinado.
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
	ErrNoFile  = failure.New("logo_missing", "upload the image before confirming")
	ErrInvalid = failure.New("invalid_logo", "the logo must be PNG, JPEG or WebP up to 1 MB")
)

type Files interface {
	UploadURL(ctx context.Context, key string) (string, error)
	Read(ctx context.Context, key string, limit int64) ([]byte, error)
	Write(ctx context.Context, key string, data []byte, contentType string) error
	Remove(ctx context.Context, key string) error
	ViewURL(ctx context.Context, key string) (string, error)
}

// Publish valida o que foi enviado e grava em `to`, uma chave que o link de envio não alcança.
func Publish(ctx context.Context, files Files, from, to string) error {
	data, err := files.Read(ctx, from, MaxSize+1)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNoFile
	}
	if err != nil {
		return err
	}
	// o tipo vem do conteúdo, não do que o cliente declarou; SVG fica de fora por aceitar script
	contentType := http.DetectContentType(data)
	valid := contentType == "image/png" || contentType == "image/jpeg" || contentType == "image/webp"
	if len(data) > MaxSize || !valid {
		Remove(ctx, files, from)
		return ErrInvalid
	}
	if err := files.Write(ctx, to, data, contentType); err != nil {
		return err
	}
	Remove(ctx, files, from)
	return nil
}

// Remove apaga sem interromper a operação: a falha só vai para o log.
func Remove(ctx context.Context, files Files, key string) {
	if err := files.Remove(context.WithoutCancel(ctx), key); err != nil {
		log.Printf("remover %s: %v", key, err)
	}
}
