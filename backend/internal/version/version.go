package version

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type Status string

const (
	Uploading Status = "uploading"
	Waiting   Status = "waiting"
	Expired   Status = "expired"
	Approved  Status = "approved"
	Refused   Status = "refused"
)

type Version struct {
	ID          uuid.UUID         `json:"id"`
	Tag         string            `json:"tag"`
	Platform    platform.Platform `json:"platform"`
	Filename    string            `json:"filename"`
	Changelog   string            `json:"changelog"`
	StoragePath string            `json:"-"`
	UploadedBy  uuid.UUID         `json:"uploadedBy"`
	PackageID   uuid.UUID         `json:"packageId"`
	Status      Status            `json:"status"`
	KeyID       string            `json:"keyId,omitempty"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	Arch        platform.Arch     `json:"arch"`
	SHA256      string            `json:"sha256,omitempty"`
	Size        int64             `json:"size,omitempty"`
	Signature   string            `json:"signature,omitempty"`
	Format      string            `json:"format,omitempty"`
	Stable      bool              `json:"stable"`
	Next        []Status          `json:"next,omitempty"`
}

var transitions = map[Status][]Status{
	Waiting:  {Approved, Refused},
	Approved: {Expired},
}

func (v *Version) UpdateStatus(next Status) error {
	if !slices.Contains(transitions[v.Status], next) {
		return fmt.Errorf("transição inválida: %s -> %s", v.Status, next)
	}
	v.Status = next
	return nil
}

var validFormat = regexp.MustCompile(`^[a-z0-9]{1,16}$`)

const maxSize = 500 << 20

func validSize(size int64) bool {
	return size > 0 && size <= maxSize
}

func (v Version) Artifact(identifier string) release.Artifact {
	return release.Artifact{
		Identifier: identifier, Version: v.Tag, Platform: string(v.Platform), Arch: string(v.Arch), SHA256: v.SHA256,
	}
}

func (v *Version) normalize() error {
	v.Tag = strings.TrimSpace(v.Tag)
	v.Filename = cleanName(v.Filename)
	v.Arch = cmp.Or(v.Arch, platform.Universal)
	v.Format = formatOf(v.Filename)
	if !validText(v.Tag, v.Changelog) || !v.Platform.Valid() || !v.Arch.Valid() ||
		v.Filename == "." || v.Filename == ".." || v.Filename == "/" {
		return ErrInvalidInput
	}
	return nil
}

func (v Version) uploadPath(name string) string {
	return "uploads/" + v.ID.String() + "/" + name
}

func (v Version) storedPath() string {
	return "versions/" + v.ID.String() + "/" + id.New().String() + "/" + v.Filename
}

func (v Version) visibleTo(onlyApproved bool) bool {
	return !onlyApproved || v.Status == Approved
}

func (v Version) canRetag() error {
	if v.Signature != "" {
		return ErrSignedTag
	}
	return nil
}

func cleanName(name string) string {
	return path.Base(strings.ReplaceAll(name, `\`, "/"))
}

func formatOf(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(cleanName(filename)), "."))
	if validFormat.MatchString(ext) {
		return ext
	}
	return ""
}

func validText(tag, changelog string) bool {
	return tag != "" && utf8.RuneCountInString(tag) <= 50 && utf8.RuneCountInString(changelog) <= 10000
}
