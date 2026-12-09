package version

import (
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/platform"
)

type Status string

const (
	// Uploading só sai por Complete, por isso não está em transitions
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
	TokenID     string            `json:"tokenId,omitempty"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	Arch        platform.Arch     `json:"arch"`
	SHA256      string            `json:"sha256,omitempty"`
	Size        int64             `json:"size,omitempty"`
	Signature   string            `json:"signature,omitempty"`
	Format      string            `json:"format,omitempty"`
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
