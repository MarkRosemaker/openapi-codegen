// This file is written by hand, not by the generator.
//
// It pins that a client needs every key the one security requirement lists, as Geniuslink's key and its secret:
// NewClient fails without either, and a call sends both.

package twokeys

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNewClient_EveryKey(t *testing.T) {
	for _, missing := range []string{"LINKS_API_KEY", "LINKS_API_SECRET"} {
		t.Run(missing, func(t *testing.T) {
			t.Setenv("LINKS_API_KEY", "key")
			t.Setenv("LINKS_API_SECRET", "secret")
			t.Setenv(missing, "")

			if _, err := NewClient(); err == nil || !strings.Contains(err.Error(), missing) {
				t.Fatalf("got %v, want an error naming %s", err, missing)
			}
		})
	}
}

func TestBothKeysSent(t *testing.T) {
	t.Setenv("LINKS_API_KEY", "")
	t.Setenv("LINKS_API_SECRET", "")

	var got http.Header

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count": 2}`))
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(WithAPIKey("key"), WithSecret("secret"), WithBaseURL(u))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.ListLinks(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got.Get("X-Api-Key") != "key" || got.Get("X-Api-Secret") != "secret" {
		t.Errorf("sent X-Api-Key %q and X-Api-Secret %q, want key and secret", got.Get("X-Api-Key"), got.Get("X-Api-Secret"))
	}
}
