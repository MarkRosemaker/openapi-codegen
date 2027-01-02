// This file is written by hand, not by the generator.
//
// It pins what the document's own security, [{}, {"token": []}], lets a client do: start and call without a token.

package lenient

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
)

func TestOptionalToken(t *testing.T) {
	t.Setenv("LENIENT_TOKEN", "")

	var got []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header["Authorization"]

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	for token, want := range map[string][]string{"": nil, "abc": {"Bearer abc"}} {
		c, err := NewClient(WithBaseURL(u), WithBearer(token))
		if err != nil {
			t.Fatal(err)
		}

		if _, err := c.GetEvent(t.Context()); err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(got, want) {
			t.Errorf("token %q: sent %q, want %q", token, got, want)
		}
	}

	c, err := NewClient(WithBaseURL(u))
	if err != nil {
		t.Fatal(err)
	}

	if err := c.PatchEvent(t.Context(), EventPatch{}); err == nil || err.Error() != "bearer token LENIENT_TOKEN not provided" {
		t.Errorf("a call that requires the token: got %v", err)
	}
}
