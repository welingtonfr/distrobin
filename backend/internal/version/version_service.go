package version

import (
	"context"
	"errors"
	"log"
	"path"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/storage"
)

var (
	ErrInvalidInput      = errors.New("informe tag (até 50 caracteres), plataforma válida, nome do arquivo e changelog de até 10000 caracteres")
	ErrInvalidPackage    = errors.New("pacote inexistente")
	ErrTagTaken          = errors.New("essa tag já existe para o pacote nessa plataforma")
	ErrNotFound          = errors.New("versão não encontrada")
	ErrNoFile            = errors.New("envie o arquivo antes de confirmar")
	ErrTooLarge          = errors.New("arquivo grande demais")
	ErrInvalidTransition = errors.New("mudança de status não permitida")
)

// shortcut: limite fixo de 500 MB, virar configuração se algum binário passar disso
const maxSize = 500 << 20

// Store: Create devolve ErrTagTaken e ErrInvalidPackage; UpdateStatus e MarkUploaded só gravam se o status não tiver mudado.
type Store interface {
	List(ctx context.Context, packageID uuid.UUID, onlyApproved bool) ([]Version, error)
	Find(ctx context.Context, versionID uuid.UUID) (Version, error)
	Create(ctx context.Context, v Version) error
	Update(ctx context.Context, v Version) error
	UpdateStatus(ctx context.Context, versionID uuid.UUID, from, to Status) error
	MarkUploaded(ctx context.Context, versionID uuid.UUID, storagePath string) error
	Delete(ctx context.Context, versionID uuid.UUID) error
}

type Files interface {
	UploadURL(ctx context.Context, key string) (string, error)
	Copy(ctx context.Context, from, to string) (int64, error)
	Remove(ctx context.Context, key string) error
	DownloadURL(ctx context.Context, key, filename string) (string, error)
}

type Service struct {
	store Store
	files Files
}

func NewService(store Store, files Files) *Service {
	return &Service{store: store, files: files}
}

func (s *Service) List(ctx context.Context, packageID uuid.UUID, onlyApproved bool) ([]Version, error) {
	return s.store.List(ctx, packageID, onlyApproved)
}

// Find esconde (como inexistente) o que ainda não foi aprovado quando onlyApproved.
func (s *Service) Find(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err == nil && onlyApproved && v.Status != Approved {
		return Version{}, ErrNotFound
	}
	return v, err
}

// Create registra a versão e devolve o link para o envio do arquivo.
func (s *Service) Create(ctx context.Context, v Version) (Version, string, error) {
	v.Tag = strings.TrimSpace(v.Tag)
	// o nome vem do cliente: descarta qualquer caminho, com / ou \
	v.Filename = path.Base(strings.ReplaceAll(v.Filename, `\`, "/"))
	if !validText(v.Tag, v.Changelog) || !v.Platform.Valid() ||
		v.Filename == "." || v.Filename == ".." || v.Filename == "/" {
		return Version{}, "", ErrInvalidInput
	}
	v.ID, v.Status = id.New(), Uploading
	v.StoragePath = "uploads/" + v.ID.String() + "/" + v.Filename

	link, err := s.files.UploadURL(ctx, v.StoragePath)
	if err != nil {
		return Version{}, "", err
	}
	if err := s.store.Create(ctx, v); err != nil {
		return Version{}, "", err
	}
	v, err = s.store.Find(ctx, v.ID)
	return v, link, err
}

// Complete move o arquivo para uma chave que o link de envio não alcança.
func (s *Service) Complete(ctx context.Context, versionID uuid.UUID) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != Uploading {
		return Version{}, ErrInvalidTransition
	}
	// chave nova a cada tentativa: uma confirmação concorrente não sobrescreve a vencedora
	final := "versions/" + v.ID.String() + "/" + id.New().String() + "/" + v.Filename
	size, err := s.files.Copy(ctx, v.StoragePath, final)
	if errors.Is(err, storage.ErrNotFound) {
		return Version{}, ErrNoFile
	}
	if err != nil {
		return Version{}, err
	}
	if size <= 0 || size > maxSize {
		s.removeFile(ctx, final)
		s.removeFile(ctx, v.StoragePath)
		return Version{}, ErrTooLarge
	}
	if err := s.store.MarkUploaded(ctx, v.ID, final); err != nil {
		s.removeFile(ctx, final)
		return Version{}, err
	}
	s.removeFile(ctx, v.StoragePath)
	return s.store.Find(ctx, v.ID)
}

func (s *Service) Update(ctx context.Context, versionID uuid.UUID, tag, changelog string) (Version, error) {
	tag = strings.TrimSpace(tag)
	if !validText(tag, changelog) {
		return Version{}, ErrInvalidInput
	}
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	v.Tag, v.Changelog = tag, changelog
	if err := s.store.Update(ctx, v); err != nil {
		return Version{}, err
	}
	return s.store.Find(ctx, versionID)
}

func (s *Service) SetStatus(ctx context.Context, versionID uuid.UUID, next Status) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	from := v.Status
	if err := v.UpdateStatus(next); err != nil {
		return Version{}, ErrInvalidTransition
	}
	if err := s.store.UpdateStatus(ctx, versionID, from, next); err != nil {
		return Version{}, err
	}
	return s.store.Find(ctx, versionID)
}

// Delete é um soft delete, por isso o arquivo continua no bucket.
func (s *Service) Delete(ctx context.Context, versionID uuid.UUID) error {
	return s.store.Delete(ctx, versionID)
}

func (s *Service) DownloadURL(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (string, error) {
	v, err := s.Find(ctx, versionID, onlyApproved)
	if err != nil {
		return "", err
	}
	if v.Status == Uploading {
		return "", ErrNotFound
	}
	return s.files.DownloadURL(ctx, v.StoragePath, v.Filename)
}

// shortcut: falha ao remover só vai para o log, limpar órfãos no bucket se começarem a aparecer
func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.files.Remove(context.WithoutCancel(ctx), key); err != nil {
		log.Printf("remover %s: %v", key, err)
	}
}

func validText(tag, changelog string) bool {
	return tag != "" && utf8.RuneCountInString(tag) <= 50 && utf8.RuneCountInString(changelog) <= 10000
}
