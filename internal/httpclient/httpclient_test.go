package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoSendsAuthorizationHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "token secret-token" {
			t.Fatalf("Authorization header = %q, want %q", got, "token secret-token")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	_, err := (Client{}).Do(context.Background(), Request{
		Method:      http.MethodGet,
		URL:         server.URL,
		AccessToken: "secret-token",
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
}

func TestDoSendsJSONBodyUnchangedWithContentType(t *testing.T) {
	body := []byte(`{"name":"repo","private":true}`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type header = %q, want %q", got, "application/json")
		}
		got, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if string(got) != string(body) {
			t.Fatalf("request body = %q, want %q", string(got), string(body))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	_, err := (Client{}).Do(context.Background(), Request{
		Method:  http.MethodPost,
		URL:     server.URL,
		Body:    body,
		BodySet: true,
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
}

func TestDoReturnsNon2xxResponseStatusAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "present")
		http.Error(w, `{"message":"nope"}`, http.StatusTeapot)
	}))
	defer server.Close()

	got, err := (Client{}).Do(context.Background(), Request{Method: http.MethodGet, URL: server.URL})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if got.StatusCode != http.StatusTeapot {
		t.Fatalf("StatusCode = %d, want %d", got.StatusCode, http.StatusTeapot)
	}
	if got.Header.Get("X-Test") != "present" {
		t.Fatalf("X-Test header = %q, want present", got.Header.Get("X-Test"))
	}
	if string(got.Body) != "{\"message\":\"nope\"}\n" {
		t.Fatalf("Body = %q, want error body", string(got.Body))
	}
}

func TestDoWithoutBodyDoesNotSetContentType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "" {
			t.Fatalf("Content-Type header = %q, want empty", got)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	_, err := (Client{}).Do(context.Background(), Request{Method: http.MethodGet, URL: server.URL})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
}
