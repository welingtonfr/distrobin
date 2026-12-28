package catalog

import (
	"cmp"
	"slices"
	"time"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/platform"
	"github.com/welingtonfr/distrobin/internal/version"
)

type Package struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	HasLogo     bool      `json:"hasLogo"`
	Category    string    `json:"category"`
	LatestTag   string    `json:"latestTag"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Build struct {
	ID        uuid.UUID         `json:"id"`
	Tag       string            `json:"tag"`
	Platform  platform.Platform `json:"platform"`
	Arch      platform.Arch     `json:"arch"`
	Format    string            `json:"format,omitempty"`
	Size      int64             `json:"size,omitempty"`
	Changelog string            `json:"changelog"`
	Stable    bool              `json:"stable"`
}

func publicPackage(p pkg.Package, categoryName string) Package {
	return Package{
		ID: p.ID, Name: p.Name, Description: p.Description, HasLogo: p.HasLogo,
		Category: categoryName, LatestTag: p.LatestTag, UpdatedAt: p.UpdatedAt,
	}
}

func publicBuild(v version.Version) Build {
	return Build{
		ID: v.ID, Tag: v.Tag, Platform: v.Platform, Arch: v.Arch, Format: v.Format,
		Size: v.Size, Changelog: v.Changelog, Stable: v.Stable,
	}
}

func listed(packages []pkg.Package, categories []category.Category) []Package {
	position := map[uuid.UUID]int{}
	for i, c := range categories {
		position[c.ID] = i
	}
	rank := func(p pkg.Package) int {
		if p.CategoryID == nil {
			return len(categories)
		}
		if i, ok := position[*p.CategoryID]; ok {
			return i
		}
		return len(categories)
	}
	published := slices.DeleteFunc(slices.Clone(packages), func(p pkg.Package) bool { return p.LatestTag == "" })
	slices.SortStableFunc(published, func(a, b pkg.Package) int { return cmp.Compare(rank(a), rank(b)) })

	result := []Package{}
	for _, p := range published {
		name := ""
		if i := rank(p); i < len(categories) {
			name = categories[i].Name
		}
		result = append(result, publicPackage(p, name))
	}
	return result
}
