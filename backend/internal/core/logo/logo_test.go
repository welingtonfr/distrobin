package logo

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type removals struct {
	Files
	removed []string
}

func (r *removals) Remove(_ context.Context, key string) error {
	r.removed = append(r.removed, key)
	return nil
}

func TestReplaceDropsTheImageThatLostItsPlace(t *testing.T) {
	broken := errors.New("database down")
	for name, c := range map[string]struct {
		previous, next string
		save           error
		removed        []string
	}{
		"replaced":    {"old", "new", nil, []string{"old"}},
		"first image": {"", "new", nil, nil},
		"taken away":  {"old", "", nil, []string{"old"}},
		"not saved":   {"old", "new", broken, []string{"new"}},
	} {
		files := &removals{}
		err := Replace(context.Background(), files, c.previous, c.next, func(context.Context, string) error { return c.save })
		if err != c.save || !slices.Equal(files.removed, c.removed) {
			t.Errorf("%s: %v, removed %v", name, err, files.removed)
		}
	}
}
