package storage

import (
	"bytes"
	"context"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
)

// Read devolve no máximo limit bytes do objeto.
func (s *S3) Read(ctx context.Context, key string, limit int64) ([]byte, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()
	data, err := io.ReadAll(io.LimitReader(object, limit))
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return nil, ErrNotFound
	}
	return data, err
}

func (s *S3) Write(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	return err
}

// ViewURL gera um link temporário para exibir o objeto no navegador.
func (s *S3) ViewURL(ctx context.Context, key string) (string, error) {
	if s.cdn != nil {
		return s.cdn.sign(key, 5*time.Minute)
	}
	link, err := s.client.PresignedGetObject(ctx, s.bucket, key, 5*time.Minute, nil)
	if err != nil {
		return "", err
	}
	return link.String(), nil
}
