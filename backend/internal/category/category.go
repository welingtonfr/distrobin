package category

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

type Category struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func newCategory(categoryID uuid.UUID, name string, order int) (Category, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Category{}, ErrInvalidName
	}
	if order < 0 || order > 9999 {
		return Category{}, ErrInvalidOrder
	}
	return Category{ID: categoryID, Name: name, Order: order}, nil
}
