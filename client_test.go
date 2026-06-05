package gorcure

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eddyjj92/gorcure/contracts"
)

// newTestClient points a Client at the given test server URL with a fixed token.
func newTestClient(url string) *Client {
	return &Client{publishURL: url, token: "test-token", http: http.DefaultClient}
}

func TestPublish_JSONEncodesData(t *testing.T) {
	var gotBody, gotAuth, gotType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")
		_, _ = w.Write([]byte("urn:uuid:abc-123"))
	}))
	defer srv.Close()

	id, err := newTestClient(srv.URL).Publish("/users/1", map[string]any{"online": true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "urn:uuid:abc-123" {
		t.Errorf("id = %q, want urn:uuid:abc-123", id)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("auth = %q", gotAuth)
	}
	if gotType != "application/x-www-form-urlencoded" {
		t.Errorf("content-type = %q", gotType)
	}
	if !strings.Contains(gotBody, "topic=%2Fusers%2F1") {
		t.Errorf("body missing topic: %q", gotBody)
	}
	if !strings.Contains(gotBody, `data=%7B%22online%22%3Atrue%7D`) {
		t.Errorf("body missing json data: %q", gotBody)
	}
}

func TestPublishUpdate_PrivateAndMultipleTopics(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte("id-1"))
	}))
	defer srv.Close()

	_, err := newTestClient(srv.URL).PublishUpdate(contracts.Update{
		Topics:  []string{"/a", "/b"},
		Data:    "hello",
		Private: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Count(gotBody, "topic=") != 2 {
		t.Errorf("want 2 topics, body: %q", gotBody)
	}
	if !strings.Contains(gotBody, "private=on") {
		t.Errorf("want private=on, body: %q", gotBody)
	}
}

func TestPublishUpdate_NoTopicsErrors(t *testing.T) {
	if _, err := newTestClient("http://unused").PublishUpdate(contracts.Update{Data: "x"}); err == nil {
		t.Fatal("expected error for missing topics")
	}
}

func TestPublishUpdate_HubErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid auth"))
	}))
	defer srv.Close()

	_, err := newTestClient(srv.URL).Publish("/t", "x")
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("want 401 error, got: %v", err)
	}
}

func TestGeneratePublisherJWT(t *testing.T) {
	tok, err := generatePublisherJWT("secret", "HS256", []string{"*"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Count(tok, ".") != 2 {
		t.Errorf("not a JWT: %q", tok)
	}

	if _, err := generatePublisherJWT("secret", "BOGUS", []string{"*"}); err == nil {
		t.Error("expected error for unsupported alg")
	}
}
