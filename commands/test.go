package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/chrisrob11/ancestrydl/pkg/ancestry"
	"github.com/urfave/cli/v3"
)

// TestBrowser tests the browser automation by opening Ancestry.com
func TestBrowser(c *cli.Command) error {
	username := c.String("username")
	password := c.String("password")
	testLogin := username != "" && password != ""

	fmt.Println("Testing browser automation...")
	if testLogin {
		fmt.Println("This will open a browser, navigate to Ancestry.com, and test login")
	} else {
		fmt.Println("This will open a browser window and navigate to Ancestry.com")
	}
	fmt.Println()

	// Create a new client
	fmt.Println("1. Creating browser client...")
	client, err := ancestry.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			fmt.Printf("Warning: failed to close browser: %v\n", err)
		}
	}()
	fmt.Println("   ✓ Browser launched successfully")

	// Setup network capture if requested
	captureNetwork := c.Bool("capture-network")
	if captureNetwork {
		fmt.Println("   ✓ Network capture enabled")
	}

	// Navigate to Ancestry.com
	if err := navigateAndSetupCapture(client, captureNetwork); err != nil {
		return err
	}

	// Get page info
	page := client.GetPage()
	if page != nil {
		info := page.MustInfo()
		fmt.Printf("   ✓ Current URL: %s\n", info.URL)
		fmt.Printf("   ✓ Page title: %s\n", info.Title)
	}

	// Test login if credentials provided
	if testLogin {
		if err := testLoginFlow(client, c); err != nil {
			return err
		}
	}

	// Keep browser open so you can see it
	waitTime := 10
	if testLogin {
		waitTime = 15
	}
	fmt.Println()
	fmt.Printf("Browser will stay open for %d seconds so you can see it...\n", waitTime)
	fmt.Println("Press Ctrl+C to close early")
	fmt.Println()
	if captureNetwork {
		fmt.Println("Navigate to 'My Trees' or other pages to capture API requests...")
	}
	time.Sleep(time.Duration(waitTime) * time.Second)

	// Display and save captured network requests
	if captureNetwork {
		if err := displayCapturedRequests(client, c); err != nil {
			fmt.Printf("Warning: %v\n", err)
		}
	}

	fmt.Println()
	fmt.Println("Test completed! Closing browser...")

	return nil
}

// navigateAndSetupCapture navigates to Ancestry and sets up network capture
func navigateAndSetupCapture(client *ancestry.Client, captureEnabled bool) error {
	fmt.Println("2. Navigating to Ancestry.com...")
	if err := client.NavigateToAncestry(); err != nil {
		return fmt.Errorf("failed to navigate: %w", err)
	}
	fmt.Println("   ✓ Navigation successful")

	// Enable network capture after navigation
	if captureEnabled {
		if err := client.EnableNetworkCapture(); err != nil {
			fmt.Printf("   ✗ Warning: Failed to enable network capture: %v\n", err)
		}
	}

	return nil
}

// testLoginFlow handles the login testing logic
func testLoginFlow(client *ancestry.Client, c *cli.Command) error {
	username := c.String("username")
	password := c.String("password")
	noSubmit := c.Bool("no-submit")
	twoFactorMethod := c.String("2fa")

	if noSubmit {
		fmt.Println("3. Testing login (filling fields only, NOT submitting)...")
	} else {
		fmt.Println("3. Testing login...")
		if twoFactorMethod != "" {
			fmt.Printf("   2FA method: %s\n", twoFactorMethod)
		}
	}

	if err := client.LoginWithOptions(username, password, ancestry.LoginOptions{
		SkipSubmit:      noSubmit,
		TwoFactorMethod: twoFactorMethod,
	}); err != nil {
		fmt.Println("   ✗ Login failed!")
		return fmt.Errorf("authentication failed: %w", err)
	}

	if noSubmit {
		fmt.Println("   ✓ Form filled successfully (NOT submitted)")
		fmt.Println("   → Check the browser to verify username and password are correct")
		return nil
	}

	return handleSuccessfulLogin(client)
}

// handleSuccessfulLogin handles post-login tasks including cookie extraction
func handleSuccessfulLogin(client *ancestry.Client) error {
	fmt.Println("   ✓ Login successful!")

	// Verify logged in state
	if client.IsLoggedIn() {
		fmt.Println("   ✓ User is authenticated")
	}

	// Show current page after login
	page := client.GetPage()
	if page != nil {
		info := page.MustInfo()
		fmt.Printf("   ✓ Current URL: %s\n", info.URL)
	}

	// Extract and display cookies
	return extractAndDisplayCookies(client)
}

// extractAndDisplayCookies extracts session cookies and displays information
func extractAndDisplayCookies(client *ancestry.Client) error {
	fmt.Println("\n4. Extracting session cookies...")
	cookies, err := client.GetAncestrySessionCookies()
	if err != nil {
		fmt.Printf("   ✗ Failed to extract cookies: %v\n", err)
		return nil // Non-fatal error
	}

	fmt.Printf("   ✓ Extracted %d cookie(s) from Ancestry.com\n", len(cookies))

	// Display cookie names (not values for security)
	for i, cookie := range cookies {
		fmt.Printf("      [%d] %s (domain: %s, secure: %t, httpOnly: %t)\n",
			i+1, cookie.Name, cookie.Domain, cookie.Secure, cookie.HTTPOnly)
	}

	// Serialize cookies for storage
	cookiesJSON, err := ancestry.SerializeCookies(cookies)
	if err != nil {
		fmt.Printf("   ✗ Failed to serialize cookies: %v\n", err)
		return nil // Non-fatal error
	}

	fmt.Printf("   ✓ Cookies serialized (%d bytes)\n", len(cookiesJSON))
	fmt.Println("   → These cookies can be used for HTTP API requests")

	return nil
}

// displayCapturedRequests displays and optionally saves captured network requests
func displayCapturedRequests(client *ancestry.Client, c *cli.Command) error {
	requests := redactCredentials(client.GetCapturedRequests(), c.String("username"), c.String("password"))

	fmt.Println("\n=== CAPTURED NETWORK REQUESTS ===")
	fmt.Printf("Total requests captured: %d\n\n", len(requests))

	if len(requests) == 0 {
		fmt.Println("No API requests were captured.")
		fmt.Println("Try navigating to 'My Trees' or other pages to see API calls.")
		return nil
	}

	// Display each request
	for i, req := range requests {
		fmt.Printf("[%d] %s %s\n", i+1, req.Method, req.URL)
		fmt.Printf("    Status: %d\n", req.StatusCode)
		fmt.Printf("    Content-Type: %s\n", req.ContentType)
		fmt.Printf("    Timestamp: %s\n", req.Timestamp.Format("15:04:05"))

		// Show request body if present (truncated)
		if req.RequestBody != "" {
			truncated := truncateString(req.RequestBody, 100)
			fmt.Printf("    Request: %s\n", truncated)
		}

		// Show response body preview (truncated)
		if req.ResponseBody != "" {
			// Try to pretty-print JSON
			var jsonData interface{}
			if err := json.Unmarshal([]byte(req.ResponseBody), &jsonData); err == nil {
				prettyJSON, _ := json.MarshalIndent(jsonData, "    ", "  ")
				truncated := truncateString(string(prettyJSON), 200)
				fmt.Printf("    Response: %s\n", truncated)
			} else {
				truncated := truncateString(req.ResponseBody, 200)
				fmt.Printf("    Response: %s\n", truncated)
			}
		}
		fmt.Println()
	}

	// Save to file if output flag is set
	outputFile := c.String("output")
	if outputFile != "" {
		if err := saveCapturedRequests(requests, outputFile); err != nil {
			return fmt.Errorf("failed to save captured requests: %w", err)
		}
		fmt.Printf("✓ Saved %d requests to %s\n", len(requests), outputFile)
	}

	return nil
}

// jsonShortEscapes are the two-character forms JSON allows beside \uXXXX.
var jsonShortEscapes = map[rune]string{
	'"': `\"`, '\\': `\\`, '/': `\/`, '\b': `\b`, '\f': `\f`, '\n': `\n`, '\r': `\r`, '\t': `\t`,
}

// credentialPattern matches the credentials in text that is not JSON as a whole: as
// typed, percent-encoded, form-encoded or in a JSON fragment, character by character.
func credentialPattern(credentials []string) *regexp.Regexp {
	// Longest first, so a credential that contains another is replaced whole.
	credentials = slices.Clone(credentials)
	slices.SortFunc(credentials, func(a, b string) int { return len(b) - len(a) })

	var patterns []string
	for _, credential := range credentials {
		if credential == "" {
			continue
		}
		var pattern strings.Builder
		for _, char := range credential {
			percent := "%" + strings.ReplaceAll(fmt.Sprintf("% x", string(char)), " ", "%")
			var unicode strings.Builder
			for _, unit := range utf16.Encode([]rune{char}) {
				fmt.Fprintf(&unicode, `\\u%04x`, unit)
			}
			forms := []string{"(?i:" + percent + ")", "(?i:" + unicode.String() + ")"}
			if escape, ok := jsonShortEscapes[char]; ok {
				forms = append(forms, regexp.QuoteMeta(escape))
			}
			if char == ' ' {
				forms = append(forms, `\+`)
			}
			forms = append(forms, regexp.QuoteMeta(string(char)))
			pattern.WriteString("(?:" + strings.Join(forms, "|") + ")")
		}
		patterns = append(patterns, pattern.String())
	}
	if len(patterns) == 0 {
		return nil
	}
	return regexp.MustCompile(strings.Join(patterns, "|"))
}

// redactText removes the credentials from text. JSON is decoded first, so the
// result does not depend on how its strings were escaped.
func redactText(text string, pattern *regexp.Regexp) string {
	if trimmed := strings.TrimSpace(text); json.Valid([]byte(text)) && strings.ContainsAny(trimmed[:1], `{["`) {
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err == nil {
			if clean, err := json.Marshal(redactValue(value, pattern)); err == nil {
				return string(clean)
			}
		}
	}
	return pattern.ReplaceAllLiteralString(text, "[redacted]")
}

// redactValue removes the credentials from every key and value of decoded JSON,
// including JSON held inside a string.
func redactValue(value any, pattern *regexp.Regexp) any {
	switch value := value.(type) {
	case string:
		// The plain value goes first, because a password can itself look like JSON.
		return redactText(pattern.ReplaceAllLiteralString(value, "[redacted]"), pattern)
	case json.Number:
		if pattern.MatchString(value.String()) {
			return "[redacted]"
		}
	case []any:
		for i := range value {
			value[i] = redactValue(value[i], pattern)
		}
	case map[string]any:
		clean := make(map[string]any, len(value))
		for key, item := range value {
			clean[redactText(key, pattern)] = redactValue(item, pattern)
		}
		return clean
	}
	return value
}

// redactCredentials returns copies of the captured requests without the sign-in values.
func redactCredentials(requests []*ancestry.CapturedRequest, credentials ...string) []*ancestry.CapturedRequest {
	pattern := credentialPattern(credentials)
	clean := make([]*ancestry.CapturedRequest, len(requests))
	for i, request := range requests {
		safe := *request
		if pattern != nil {
			for _, field := range []*string{&safe.URL, &safe.RequestBody, &safe.ResponseBody} {
				*field = redactText(*field, pattern)
			}
		}
		clean[i] = &safe
	}
	return clean
}

// saveCapturedRequests saves captured requests to a JSON file only its owner can read
func saveCapturedRequests(requests []*ancestry.CapturedRequest, filename string) error {
	data, err := json.MarshalIndent(requests, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal requests: %w", err)
	}

	// CreateTemp makes an owner-only file. Replacing the target, rather than writing
	// into it, keeps the data away from anyone who can already read an older capture.
	file, err := os.CreateTemp(filepath.Dir(filename), ".capture-*")
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	if err := os.Rename(file.Name(), filename); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	return nil
}

// truncateString truncates a string to maxLen and adds "..." if truncated
func truncateString(s string, maxLen int) string {
	// Remove newlines and extra spaces
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	s = strings.TrimSpace(s)

	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
