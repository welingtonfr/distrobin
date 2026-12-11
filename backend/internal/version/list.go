package version

import (
	"context"
	"uuid"
)

const (
	defaultPage = 50
	maxPage     = 100
)

type Page struct {
	Items []Version `json:"items"`
	Next  string    `json:"next,omitempty"`
}

func (s *Service) List(ctx context.Context, packageID uuid.UUID, onlyApproved bool, before string, limit int) (Page, error) {
	if before != "" {
		if _, err := uuid.Parse(before); err != nil {
			return Page{}, ErrInvalidInput
		}
	}
	if limit < 1 || limit > maxPage {
		limit = defaultPage
	}
	rows, err := s.store.List(ctx, packageID, onlyApproved, before, limit+1)
	if err != nil {
		return Page{}, err
	}
	return paginate(rows, limit), nil
}

func paginate(rows []Version, limit int) Page {
	page := Page{Items: []Version{}}
	tags, current := 0, ""
	for _, v := range rows {
		if tags == 0 || v.Tag != current {
			tags, current = tags+1, v.Tag
		}
		if tags > limit {
			page.Next = page.Items[len(page.Items)-1].ID.String()
			break
		}
		page.Items = append(page.Items, v)
	}
	return page
}
