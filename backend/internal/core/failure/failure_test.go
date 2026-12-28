package failure

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	cases := []struct {
		err    error
		status int
		body   string
	}{
		{fmt.Errorf("context: %w", Forbidden), http.StatusForbidden, `{"code":"forbidden","message":"permission denied"}`},
		{errors.New("secret detail"), http.StatusInternalServerError, `{"code":"internal_error","message":"internal error"}`},
	}
	for _, c := range cases {
		recorder := httptest.NewRecorder()
		Write(recorder, httptest.NewRequest(http.MethodGet, "/", nil), c.err)
		if got := strings.TrimSpace(recorder.Body.String()); recorder.Code != c.status || got != c.body {
			t.Errorf("got %d %s, want %d %s", recorder.Code, got, c.status, c.body)
		}
	}
}

func TestEveryCodeHasATranslation(t *testing.T) {
	locale, err := os.ReadFile("../../../../web/src/i18n/locales/en.ts")
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`\bNew\("([a-z_]+)", "`)
	source := os.DirFS("../..")
	found := 0
	err = fs.WalkDir(source, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		content, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		for _, match := range pattern.FindAllStringSubmatch(string(content), -1) {
			found++
			if !strings.Contains(string(locale), " "+match[1]+":") {
				t.Errorf("%s: code %q has no translation", path, match[1])
			}
		}
		return nil
	})
	if err != nil || found == 0 {
		t.Fatalf("found %d codes: %v", found, err)
	}
}
