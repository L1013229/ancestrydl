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

func TestVerboseLogIsOwnerOnlyEvenWhenAnEarlierVersionCreatedIt(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(httpLogPath, nil, 0644); err != nil {
		t.Fatal(err)
	}
	client, err := NewAPIClient([]*proto.NetworkCookie{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(httpLogPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("log mode is %o, want 600", info.Mode().Perm())
	}
}
