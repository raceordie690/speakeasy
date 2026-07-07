package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newTestServer builds the full router against a fresh TEST_DATABASE_URL
// schema (seed drivers included) and returns an httptest server.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	pool.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	deps, err := BuildDeps(ctx, Config{DatabaseURL: url}, logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(deps.Close)

	srv := httptest.NewServer(NewRouter(deps))
	t.Cleanup(srv.Close)
	return srv
}

// testClient is an HTTP client with a cookie jar (one signed-in user).
func testClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

// doJSON performs a request and decodes the JSON response into out (if
// non-nil), returning the status code.
func doJSON(t *testing.T, c *http.Client, method, url string, body any, out any) int {
	t.Helper()
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil && err != io.EOF {
			t.Fatalf("%s %s: decode response: %v", method, url, err)
		}
	}
	return resp.StatusCode
}

// register creates a fresh user and returns a signed-in client.
func register(t *testing.T, srv *httptest.Server, email string) *http.Client {
	t.Helper()
	c := testClient(t)
	status := doJSON(t, c, "POST", srv.URL+"/api/v1/auth/register", map[string]string{
		"email": email, "password": "correct horse battery", "display_name": "Tester",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("register: status %d", status)
	}
	return c
}

func TestAuthLifecycle(t *testing.T) {
	srv := newTestServer(t)
	c := register(t, srv, "alice@example.com")

	// Session cookie works.
	var me map[string]string
	if status := doJSON(t, c, "GET", srv.URL+"/api/v1/auth/me", nil, &me); status != 200 {
		t.Fatalf("me: status %d", status)
	}
	if me["email"] != "alice@example.com" {
		t.Errorf("me email = %q", me["email"])
	}

	// Duplicate email rejected.
	c2 := testClient(t)
	if status := doJSON(t, c2, "POST", srv.URL+"/api/v1/auth/register", map[string]string{
		"email": "alice@example.com", "password": "another password",
	}, nil); status != http.StatusConflict {
		t.Errorf("duplicate register: status %d, want 409", status)
	}

	// Wrong password rejected.
	if status := doJSON(t, c2, "POST", srv.URL+"/api/v1/auth/login", map[string]string{
		"email": "alice@example.com", "password": "wrong",
	}, nil); status != http.StatusUnauthorized {
		t.Errorf("bad login: status %d, want 401", status)
	}

	// Correct login works.
	if status := doJSON(t, c2, "POST", srv.URL+"/api/v1/auth/login", map[string]string{
		"email": "Alice@Example.com", "password": "correct horse battery",
	}, nil); status != http.StatusOK {
		t.Errorf("login: status %d, want 200", status)
	}

	// Logout revokes the session server-side.
	if status := doJSON(t, c, "POST", srv.URL+"/api/v1/auth/logout", nil, nil); status != http.StatusNoContent {
		t.Fatalf("logout: status %d", status)
	}
	if status := doJSON(t, c, "GET", srv.URL+"/api/v1/auth/me", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("me after logout: status %d, want 401", status)
	}

	// Anonymous access rejected.
	if status := doJSON(t, testClient(t), "GET", srv.URL+"/api/v1/auth/me", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("anonymous me: status %d, want 401", status)
	}

	// Weak password rejected.
	if status := doJSON(t, testClient(t), "POST", srv.URL+"/api/v1/auth/register", map[string]string{
		"email": "bob@example.com", "password": "short",
	}, nil); status != http.StatusUnprocessableEntity {
		t.Errorf("weak password: status %d, want 422", status)
	}
}
