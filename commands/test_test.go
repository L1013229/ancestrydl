package commands

import (
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisrob11/ancestrydl/pkg/ancestry"
)

func TestCaptureHoldsNoSignInValuesHoweverTheBrowserWroteThem(t *testing.T) {
	const username, password = "someone@example.com", `p&s"s wörd!*`
	for name, body := range map[string]string{
		"JSON.stringify":     `{"u":"someone@example.com","p":"p&s\"s wörd!*","keep":"kept"}`,
		"JSON unicode":       `{"u":"someone\u0040example.com","p":"p\u0026s\u0022s w\u00F6rd!*","keep":"kept"}`,
		"encodeURIComponent": `u=someone%40example.com&p=p%26s%22s%20w%C3%B6rd!*&keep=kept`,
		"form":               `u=someone%40example.com&p=p%26s%22s+w%c3%b6rd%21*&keep=kept`,
	} {
		t.Run(name, func(t *testing.T) {
			captured := []*ancestry.CapturedRequest{{URL: "https://example.com/?" + body, RequestBody: body, ResponseBody: body}}
			clean := redactCredentials(captured, username, password)[0]
			for _, field := range []string{clean.URL, clean.RequestBody, clean.ResponseBody} {
				if strings.Contains(field, "someone") || strings.Contains(field, "rd") || strings.Count(field, "[redacted]") != 2 {
					t.Errorf("sign-in values survive: %s", field)
				}
				if !strings.Contains(field, "kept") {
					t.Errorf("other fields were lost: %s", field)
				}
			}
			if captured[0].RequestBody != body {
				t.Error("the original request was changed")
			}
		})
	}
}

func TestCaptureHoldsNoPasswordWithEscapedCharacters(t *testing.T) {
	const username = "someone@example.com"
	for name, password := range map[string]string{
		"tab":       "pass\tword",
		"newline":   "pass\nword",
		"quote":     `pass"word`,
		"ampersand": "pass&word",
		"all":       "pass\t\n\"&word",
		"digits":    "1234567890",
		"JSON text": `"pass\u0077ord"`,
		// Replacing the username first would leave the rest of this password behind.
		"username inside": username + "-word",
	} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(map[string]any{"user": username, "secret": []string{password}, "keep": "kept", "id": json.Number("12345678901234567890123")})
			if err != nil {
				t.Fatal(err)
			}
			nested, err := json.Marshal(map[string]string{"payload": string(encoded)})
			if err != nil {
				t.Fatal(err)
			}
			form := url.Values{"user": {username}, "secret": {password}, "keep": {"kept"}}.Encode()
			fragment := "data=" + string(encoded)
			for _, body := range []string{string(encoded), string(nested), form, fragment} {
				clean := redactCredentials([]*ancestry.CapturedRequest{{RequestBody: body}}, username, password)[0].RequestBody
				if strings.Contains(clean, "someone") || strings.Contains(clean, "word") || strings.Contains(clean, `"1234567890"`) || strings.Count(clean, "[redacted]") < 2 {
					t.Errorf("sign-in values survive: %s", clean)
				}
				if !strings.Contains(clean, "kept") {
					t.Errorf("other fields were lost: %s", clean)
				}
				if json.Valid([]byte(body)) && !json.Valid([]byte(clean)) {
					t.Errorf("no longer JSON: %s", clean)
				}
			}
		})
	}
}

func TestSavingOverAWorldReadableCaptureExposesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "api-log.json")
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	// Another user could have opened the old file while its mode allowed it.
	earlier, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = earlier.Close() }()

	if err := saveCapturedRequests([]*ancestry.CapturedRequest{{RequestBody: "private"}}, path); err != nil {
		t.Fatal(err)
	}
	if seen, err := io.ReadAll(earlier); err != nil || len(seen) != 0 {
		t.Errorf("a reader of the old file saw %q, %v", seen, err)
	}
	saved, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(saved), "private") {
		t.Errorf("saved %q, %v", saved, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("capture mode is %o, want 600", info.Mode().Perm())
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
		t.Errorf("a temporary file was left behind: %v", files)
	}
}
