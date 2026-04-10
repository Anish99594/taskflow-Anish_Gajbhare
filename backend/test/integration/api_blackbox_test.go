//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

// Run against a live API (e.g. docker compose up). Example:
//   TASKFLOW_API_URL=http://localhost:8080 go test -tags=integration ./test/integration/...

func baseURL() string {
	u := os.Getenv("TASKFLOW_API_URL")
	if u == "" {
		return "http://localhost:8080"
	}
	return u
}

func TestLoginSeedUser(t *testing.T) {
	c := &http.Client{Timeout: 10 * time.Second}
	body, _ := json.Marshal(map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	})
	res, err := c.Post(baseURL()+"/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login status %d", res.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.AccessToken == "" {
		t.Fatal("empty token")
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	c := &http.Client{Timeout: 10 * time.Second}
	body, _ := json.Marshal(map[string]string{
		"email":    "test@example.com",
		"password": "wrong-password",
	})
	res, err := c.Post(baseURL()+"/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.StatusCode)
	}
}

func TestProjectsWithToken(t *testing.T) {
	c := &http.Client{Timeout: 10 * time.Second}
	loginBody, _ := json.Marshal(map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	})
	res, err := c.Post(baseURL()+"/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	var login struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&login)
	res.Body.Close()
	if login.AccessToken == "" {
		t.Fatal("login failed — is the API running and seeded?")
	}

	req, _ := http.NewRequest(http.MethodGet, baseURL()+"/projects", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	res2, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusOK {
		t.Fatalf("projects %d", res2.StatusCode)
	}
	var out struct {
		Projects []struct {
			ID string `json:"id"`
		} `json:"projects"`
	}
	if err := json.NewDecoder(res2.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Projects) < 1 {
		t.Fatal("expected at least one project from seed")
	}
}
