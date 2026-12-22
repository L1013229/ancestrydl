package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisrob11/ancestrydl/pkg/ancestry"
)

func TestSavedCaptureIsPrivateAndHoldsNoSignInValues(t *testing.T) {
	const username, password = "someone@example.com", `p&s"s word`
	captured := []*ancestry.CapturedRequest{
		{URL: "https://example.com/signin?u=someone%40example.com", RequestBody: `{"username":"someone@example.com","password":"p\u0026s\"s word","keep":"kept"}`},
		{URL: "https://example.com/form", RequestBody: "password=p%26s%22s+word&keep=kept"},
	}
	path := filepath.Join(t.TempDir(), "api-log.json")
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := saveCapturedRequests(redactCredentials(captured, username, password), path); err != nil {
		t.Fatal(err)
	}

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, leaked := range []string{"someone", "s+word", "s word"} {
		if strings.Contains(string(saved), leaked) {
			t.Errorf("saved capture holds %q:\n%s", leaked, saved)
		}
	}
	if strings.Count(string(saved), "kept") != 2 {
		t.Errorf("saved capture lost other fields:\n%s", saved)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("capture mode is %o, want 600", info.Mode().Perm())
	}
}
