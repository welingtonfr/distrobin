// Package storage guarda arquivos em um serviço compatível com S3 (AWS S3, Cloudflare R2, MinIO).
package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var ErrNotFound = errors.New("arquivo não encontrado no bucket")

type S3 struct {
	client *minio.Client
	bucket string
	cdn    *cdn
}

func FromEnv(getenv func(string) string) (*S3, error) {
	endpoint, err := url.Parse(getenv("S3_ENDPOINT"))
	bucket, key, secret := getenv("S3_BUCKET"), getenv("S3_ACCESS_KEY"), getenv("S3_SECRET_KEY")
	if err != nil || endpoint.Host == "" || bucket == "" || key == "" || secret == "" {
		return nil, errors.New("defina S3_ENDPOINT (com http:// ou https://), S3_BUCKET, S3_ACCESS_KEY e S3_SECRET_KEY")
	}
	client, err := minio.New(endpoint.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(key, secret, ""),
		Secure: endpoint.Scheme == "https",
		Region: getenv("S3_REGION"),
	})
	if err != nil {
		return nil, err
	}
	cdn, err := cdnFromEnv(getenv)
	if err != nil {
		return nil, err
	}
	return &S3{client: client, bucket: bucket, cdn: cdn}, nil
}

// UploadURL gera um link temporário para o cliente enviar o arquivo direto ao bucket.
func (s *S3) UploadURL(ctx context.Context, key string) (string, error) {
	link, err := s.client.PresignedPutObject(ctx, s.bucket, key, time.Hour)
	if err != nil {
		return "", err
	}
	return link.String(), nil
}

// Copy copia o objeto e devolve o tamanho da cópia.
func (s *S3) Copy(ctx context.Context, from, to string) (int64, error) {
	_, err := s.client.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: s.bucket, Object: to},
		minio.CopySrcOptions{Bucket: s.bucket, Object: from})
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	info, err := s.client.StatObject(ctx, s.bucket, to, minio.StatObjectOptions{})
	return info.Size, err
}

func (s *S3) SHA256(ctx context.Context, key string) (string, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return "", err
	}
	defer object.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, object); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func (s *S3) Remove(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

// DownloadURL gera um link temporário, para o binário não passar pela API.
func (s *S3) DownloadURL(ctx context.Context, key, filename string) (string, error) {
	if s.cdn != nil {
		return s.cdn.sign(key, 5*time.Minute)
	}
	params := url.Values{}
	params.Set("response-content-disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	link, err := s.client.PresignedGetObject(ctx, s.bucket, key, 5*time.Minute, params)
	if err != nil {
		return "", err
	}
	return link.String(), nil
}
