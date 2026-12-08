package settings

import (
	"context"
	"testing"
)

type fakeStore struct{ Store }

func (fakeStore) Save(context.Context, string, string) error { return nil }
func (fakeStore) Get(context.Context) (Settings, error)      { return Settings{}, nil }

func TestUpdateValidation(t *testing.T) {
	service := NewService(fakeStore{}, nil)
	for color, want := range map[string]error{
		"":                        nil,
		"#1A2b3c":                 nil,
		"red":                     ErrInvalidInput,
		"#fff":                    ErrInvalidInput,
		"#000000;}body{display:0": ErrInvalidInput,
	} {
		if _, err := service.Update(context.Background(), "x", color); err != want {
			t.Errorf("%q: %v, esperado %v", color, err, want)
		}
	}
}
