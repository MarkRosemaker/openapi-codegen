// This file is written by hand, not by the generator.
//
// It pins that a user's token goes beside an app's key, as Trakt takes them: NewClient needs the key alone, and each
// operation sends the token where it takes one, and fails before sending where it requires the one that is missing.

package keytoken

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNewClient_KeyAlone(t *testing.T) {
	t.Setenv("MOVIES_ACCESS_TOKEN", "")
	t.Setenv("MOVIES_CLIENT_ID", "key")

	if _, err := NewClient(); err != nil {
		t.Error(err)
	}

	t.Setenv("MOVIES_CLIENT_ID", "")

	if _, err := NewClient(WithBearer("token")); err == nil || !strings.Contains(err.Error(), "MOVIES_CLIENT_ID") {
		t.Errorf("got %v, want an error naming MOVIES_CLIENT_ID", err)
	}
}

func TestTokenBesideKey(t *testing.T) {
	for name, tc := range map[string]struct {
		call        func(*Client, context.Context) (*Count, error)
		with        string // the Authorization sent with a token
		needsBearer bool
	}{
		"takes none":  {call: (*Client).GetTrending},
		"takes one":   {call: (*Client).GetMovies, with: "Bearer token"},
		"requires it": {call: (*Client).GetWatched, with: "Bearer token", needsBearer: true},
	} {
		for _, token := range []string{"", "token"} {
			t.Run(name+", given "+token, func(t *testing.T) {
				t.Setenv("MOVIES_ACCESS_TOKEN", token)
				t.Setenv("MOVIES_CLIENT_ID", "key")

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

				c, err := NewClient(WithBaseURL(u))
				if err != nil {
					t.Fatal(err)
				}

				_, err = tc.call(c, t.Context())

				if tc.needsBearer && token == "" {
					if err == nil || !strings.Contains(err.Error(), "MOVIES_ACCESS_TOKEN") || got != nil {
						t.Errorf("got %v, having sent %v, want an error naming MOVIES_ACCESS_TOKEN before sending", err, got)
					}

					return
				}

				if err != nil {
					t.Fatal(err)
				}

				want := tc.with
				if token == "" {
					want = ""
				}

				if got.Get("X-Client") != "key" || got.Get("Authorization") != want {
					t.Errorf("sent X-Client %q and Authorization %q, want key and %q", got.Get("X-Client"), got.Get("Authorization"), want)
				}
			})
		}
	}
}
