//nolint:testpackage // These tests exercise unexported request and selection helpers.
package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSelectStorePrecedence(t *testing.T) {
	stores := []store{{ID: "first", Name: "First"}, {ID: "cookie", Name: "Cookie"}, {ID: "configured", Name: "Configured"}}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: "fgalens.store", Value: "cookie", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})

	if got, ok := selectStore(r, stores, "configured"); !ok || got != "cookie" {
		t.Fatalf("cookie selection = %q, %v", got, ok)
	}

	r = httptest.NewRequest(http.MethodGet, "/", nil)
	if got, ok := selectStore(r, stores, "configured"); !ok || got != "configured" {
		t.Fatalf("configured selection = %q, %v", got, ok)
	}

	if got, ok := selectStore(httptest.NewRequest(http.MethodGet, "/", nil), stores, "missing"); !ok || got != "first" {
		t.Fatalf("first selection = %q, %v", got, ok)
	}
}

func TestValidateTuples(t *testing.T) {
	if err := validateTuples([]tuple{{User: "user:a", Relation: "viewer", Object: "document:d"}}); err != nil {
		t.Fatal(err)
	}

	if err := validateTuples(nil); err == nil {
		t.Fatal("expected empty tuple error")
	}

	if err := validateTuples([]tuple{{User: "user:a"}}); err == nil {
		t.Fatal("expected incomplete tuple error")
	}
}

func TestWriteTuplesPayload(t *testing.T) {
	var got string

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/stores/store-1/write" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		got = string(body)

		return &http.Response{StatusCode: http.StatusNoContent, Status: "204 No Content", Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}

	a := &app{cfg: config{APIURL: "http://api.test", Token: "token"}, http: client}

	err := a.writeTuples(t.Context(), "store-1", []tuple{{User: "user:a", Relation: "viewer", Object: "document:d"}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(got, `"writes":{"tuple_keys":[{"user":"user:a","relation":"viewer","object":"document:d"}]}`) {
		t.Fatalf("payload = %s", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
