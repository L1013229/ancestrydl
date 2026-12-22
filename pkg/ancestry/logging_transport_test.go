package ancestry

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-rod/rod/lib/proto"
)

func TestVerboseLogHoldsNoCredentialsOrBodies(t *testing.T) {
	t.Chdir(t.TempDir())
	const responseBody = `{"person":"secret-response-body"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("ATT"); err != nil || cookie.Value != "secret-cookie" {
			t.Errorf("request reached the server without its cookie: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "session=secret-set-cookie")
		w.Header().Set("X-New-Token", "secret-unknown-header")
		w.Header().Set("Location", "/next?code=secret-location")
		_, _ = io.WriteString(w, responseBody)
	}))
	defer server.Close()

	client, err := NewAPIClient([]*proto.NetworkCookie{}, true)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, server.URL+"/trees/42?token=secret-query", strings.NewReader("secret-request-body"))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: "ATT", Value: "secret-cookie"})
	req.Header.Set("Authorization", "Bearer secret-authorization")
	resp, err := client.httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || string(body) != responseBody {
		t.Fatalf("caller received %q, %v", body, err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}

	logged, err := os.ReadFile(httpLogPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), "secret") {
		t.Errorf("log holds a secret value:\n%s", logged)
	}
	for _, want := range []string{"POST " + server.URL + "/trees/42?token=[redacted]", "Authorization: [redacted]", "Content-Type: application/json", "RESPONSE: 200"} {
		if !strings.Contains(string(logged), want) {
			t.Errorf("log is missing %q:\n%s", want, logged)
		}
	}
}

func TestVerboseLogReplacesAnEarlierWorldReadableLog(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(httpLogPath, []byte("earlier run"), 0644); err != nil {
		t.Fatal(err)
	}
	// Another user could have opened the old file while its mode allowed it.
	earlier, err := os.Open(httpLogPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = earlier.Close() }()

	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client, err := NewAPIClient([]*proto.NetworkCookie{}, true)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.httpClient.Get(server.URL + "/trees/42")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}

	if seen, err := io.ReadAll(earlier); err != nil || string(seen) != "earlier run" {
		t.Errorf("a reader of the old file saw %q, %v", seen, err)
	}
	logged, err := os.ReadFile(httpLogPath)
	if err != nil || !strings.Contains(string(logged), "/trees/42") || strings.Contains(string(logged), "earlier run") {
		t.Errorf("new log holds %q, %v", logged, err)
	}
	info, err := os.Stat(httpLogPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("log mode is %o, want 600", info.Mode().Perm())
	}
}
