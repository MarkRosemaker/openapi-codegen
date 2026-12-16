// This file is written by hand, not by the generator.
//
// It pins what LeetCode's API needs of a client: an API key that is no secret, sent by default and read from the
// environment variable the scheme names; a session cookie besides it, sent only where set; paths that end in a slash;
// and JSON that calls itself text/html.

package defaultkey

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// sent is a client whose calls are answered by a server that keeps the path and the key of the last request.
func sent(t *testing.T, opts ...ClientOption) (*Client, *http.Request) {
	t.Helper()

	var last http.Request

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = *r

		if r.URL.Path == "/api/home/" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `{"num_total":3}`) //nolint:errcheck
	}))
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL + "/api")
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(append([]ClientOption{WithBaseURL(base)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}

	return c, &last
}

func TestDefaultKey(t *testing.T) {
	c, last := sent(t)

	got, err := c.ListProblems(t.Context(), CategoryAll)
	if err != nil {
		t.Fatal(err)
	}

	if got.NumTotal != 3 {
		t.Errorf("decoded %+v from JSON called text/html", got)
	}

	if last.URL.Path != "/api/problems/all/" {
		t.Errorf("sent to %s, want the path's trailing slash", last.URL.Path)
	}

	if key := last.Header.Get("X-Csrftoken"); key != defaultAPIKey {
		t.Errorf("sent the key %q, want the default", key)
	}

	if err := c.GetHome(t.Context()); err != nil {
		t.Fatal(err)
	}

	if last.URL.Path != "/api/home/" {
		t.Errorf("sent to %s, want /api/home/", last.URL.Path)
	}
}

func TestDefaultKey_fromEnvironment(t *testing.T) {
	t.Setenv("PROBLEMS_CSRF_TOKEN", "from-the-environment")

	c, last := sent(t)
	if _, err := c.ListProblems(t.Context(), CategoryAlgorithms); err != nil {
		t.Fatal(err)
	}

	if key := last.Header.Get("X-Csrftoken"); key != "from-the-environment" {
		t.Errorf("sent the key %q, want the environment's", key)
	}

	c, last = sent(t, WithAPIKey("from-an-option"))
	if _, err := c.ListProblems(t.Context(), CategoryAll); err != nil {
		t.Fatal(err)
	}

	if key := last.Header.Get("X-Csrftoken"); key != "from-an-option" {
		t.Errorf("sent the key %q, want the option's", key)
	}
}

func TestDefaultKey_session(t *testing.T) {
	t.Setenv("PROBLEMS_SESSION", "")

	c, last := sent(t)
	if _, err := c.ListProblems(t.Context(), CategoryAll); err != nil {
		t.Fatal(err)
	}

	if cookies := last.Cookies(); len(cookies) > 0 {
		t.Errorf("sent the cookies %v without a session", cookies)
	}

	t.Setenv("PROBLEMS_SESSION", "from-the-environment")

	for want, opts := range map[string][]ClientOption{
		"from-the-environment": nil,
		"from-an-option":       {WithSession("from-an-option")},
	} {
		c, last := sent(t, opts...)
		if _, err := c.ListProblems(t.Context(), CategoryAll); err != nil {
			t.Fatal(err)
		}

		if got, err := last.Cookie("SESSION"); err != nil || got.Value != want {
			t.Errorf("sent the session cookie %v, %v, want %q", got, err, want)
		}

		if key := last.Header.Get("X-Csrftoken"); key != defaultAPIKey {
			t.Errorf("sent the key %q beside the session, want the default", key)
		}
	}
}

// service answers ListProblems; it implements nothing else.
type service struct{ Service }

func (service) ListProblems(context.Context, Category) (*ProblemList, error) {
	return &ProblemList{NumTotal: 7}, nil
}

// TestServer serves the path with its trailing slash only, as the client sends it, and its JSON as text/html.
func TestServer(t *testing.T) {
	mux := http.NewServeMux()
	RegisterService(service{}, mux, "/api")

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	for path, want := range map[string]int{"/api/problems/all/": http.StatusOK, "/api/problems/all/more": http.StatusNotFound} {
		rsp, err := http.Get(srv.URL + path) //nolint:noctx
		if err != nil {
			t.Fatal(err)
		}

		rsp.Body.Close() //nolint:errcheck

		if rsp.StatusCode != want {
			t.Errorf("%s: %d, want %d", path, rsp.StatusCode, want)
		}
	}

	base, err := url.Parse(srv.URL + "/api")
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(WithBaseURL(base))
	if err != nil {
		t.Fatal(err)
	}

	if got, err := c.ListProblems(t.Context(), CategoryAll); err != nil || got.NumTotal != 7 {
		t.Fatalf("got %+v, %v", got, err)
	}
}
