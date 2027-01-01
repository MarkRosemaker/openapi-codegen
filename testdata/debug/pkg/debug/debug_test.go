// This file is written by hand, not by the generator.
//
// It pins how a client in debug mode decodes what the specification does not
// know yet: it records the interaction, then decodes again without rejecting
// unknown members, and fails only if that fails too.

package debug

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api"
)

func serve(t *testing.T, body string) *url.URL {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	return u
}

// recorded returns the interactions the client wrote to api/interactions.json.
func recorded(t *testing.T) cassette.Interactions {
	t.Helper()

	ias, err := cassette.InteractionsReadFile("api/interactions.json")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		t.Fatal(err)
	}

	return ias
}

// sameJSON reports whether got and want are the same JSON value, however written.
func sameJSON(t *testing.T, got []byte, want string) bool {
	t.Helper()

	g, w := jsontext.Value(slices.Clone(got)), jsontext.Value(want)
	if err := g.Canonicalize(); err != nil {
		t.Fatal(err)
	}

	if err := w.Canonicalize(); err != nil {
		t.Fatal(err)
	}

	return string(g) == string(w)
}

func TestDebug_Lenient(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		call       func(*Client) (any, error)
		check      func(any) bool
	}{
		{
			name: "struct",
			body: `{"id":"a","new":1}`,
			call: func(c *Client) (any, error) { return c.GetItem(t.Context()) },
			check: func(v any) bool {
				return v.(*Item).ID == "a"
			},
		},
		{
			// unknown members inside the member the tag names, and beside it
			name: "tagged union",
			body: `{"type":"paragraph","paragraph":{"text":"hi","color":"red"},"new":true}`,
			call: func(c *Client) (any, error) { return c.GetBlock(t.Context()) },
			check: func(v any) bool {
				b := v.(*Block)
				return b.Type == "paragraph" && b.Paragraph != nil && b.Paragraph.Text == "hi"
			},
		},
		{
			name: "union",
			body: `{"meow":true,"new":1}`,
			call: func(c *Client) (any, error) { return c.GetPet(t.Context()) },
			check: func(v any) bool {
				p := v.(*Pet)
				return p.Cat != nil && p.Cat.Meow && p.Dog == nil
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())

			strict, err := NewClient(WithBaseURL(serve(t, tc.body)), WithBearer("token"))
			if err != nil {
				t.Fatal(err)
			}

			if _, err := tc.call(strict); err == nil {
				t.Fatal("without debug: decoded, want the unknown member refused")
			} else if _, ok := errors.AsType[*api.DecodingError](err); !ok {
				t.Fatalf("without debug: got %T, want *api.DecodingError", err)
			}

			if ias := recorded(t); len(ias) != 0 {
				t.Fatalf("without debug, %d interactions recorded", len(ias))
			}

			c, err := NewClient(WithBaseURL(serve(t, tc.body)), WithBearer("token"), WithDebug)
			if err != nil {
				t.Fatal(err)
			}

			v, err := tc.call(c)
			if err != nil {
				t.Fatalf("with debug: %v", err)
			}

			if !tc.check(v) {
				t.Errorf("got %+v", v)
			}

			if ias := recorded(t); len(ias) != 1 || !sameJSON(t, ias[0].Response.Body, tc.body) {
				t.Errorf("recorded %+v, want the one response", ias)
			}
		})
	}
}

func TestDebug_StillFails(t *testing.T) {
	t.Chdir(t.TempDir())

	// a member of the wrong type is no member the specification does not know, so it fails even leniently
	c, err := NewClient(WithBaseURL(serve(t, `{"id":1}`)), WithBearer("token"), WithDebug)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.GetItem(t.Context()); err == nil {
		t.Fatal("decoded, want an error")
	} else if _, ok := errors.AsType[*api.DecodingError](err); !ok {
		t.Errorf("got %T, want *api.DecodingError", err)
	}

	if ias := recorded(t); len(ias) != 1 {
		t.Errorf("recorded %d interactions, want 1", len(ias))
	}
}

func TestDebug_FileOnceMasked(t *testing.T) {
	path := t.TempDir() + "/recorded.json"

	c, err := NewClient(WithBaseURL(serve(t, `{"id":"a","password":"hunter2"}`)), WithBearer("token"), WithDebugFile(path))
	if err != nil {
		t.Fatal(err)
	}

	// polled, a call that fails the same way is added once, to the file asked for, and with its credentials masked
	for range 2 {
		if item, err := c.GetItem(t.Context()); err != nil || item.ID != "a" {
			t.Fatalf("got %+v, %v", item, err)
		}
	}

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(ias) != 1 {
		t.Fatalf("recorded %d interactions, want 1", len(ias))
	}

	if auth := ias[0].Request.Headers.Get("Authorization"); auth != "Bearer *****" || !sameJSON(t, ias[0].Response.Body, `{"id":"a","password":"*******"}`) {
		t.Errorf("recorded %s and %s, want both masked", auth, ias[0].Response.Body)
	}
}

// TestDebug_CredentialInPath records a call whose path carries a session, which no key names: it is masked all the same.
func TestDebug_CredentialInPath(t *testing.T) {
	path := t.TempDir() + "/recorded.json"

	c, err := NewClient(WithBaseURL(serve(t, `{"id":"a"}`)), WithBearer("token"), WithRecording, WithDebugFile(path))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.GetSessionItem(t.Context(), "live-session"); err != nil {
		t.Fatal(err)
	}

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := ias[0].Request.URL.Path, "/sessions/************/item"; got != want {
		t.Errorf("recorded %s, want %s", got, want)
	}
}

// TestDebug_RawBody records a call whose body is sent as it is, which may be large: that there was one, not what it held.
func TestDebug_RawBody(t *testing.T) {
	path := t.TempDir() + "/recorded.json"

	var got string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(WithBaseURL(u), WithBearer("token"), WithRecording, WithDebugFile(path))
	if err != nil {
		t.Fatal(err)
	}

	if err := c.SendText(t.Context(), strings.NewReader("a large text")); err != nil || got != "a large text" {
		t.Fatalf("sent %q, %v", got, err)
	}

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if req := ias[0].Request; req.Body != nil || !req.BodyOmitted {
		t.Errorf("recorded the body %s, omitted: %t", req.Body, req.BodyOmitted)
	}
}

func TestDebug_Recording(t *testing.T) {
	t.Run("debug mode alone adds no call it decodes", func(t *testing.T) {
		t.Chdir(t.TempDir())

		c, err := NewClient(WithBaseURL(serve(t, `{"id":"a"}`)), WithBearer("token"), WithDebug)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := c.GetItem(t.Context()); err != nil {
			t.Fatal(err)
		}

		if ias := recorded(t); len(ias) != 0 {
			t.Errorf("recorded %d interactions, want none", len(ias))
		}
	})

	t.Run("adds a call it decodes", func(t *testing.T) {
		t.Chdir(t.TempDir())

		c, err := NewClient(WithBaseURL(serve(t, `{"id":"a"}`)), WithBearer("token"), WithRecording)
		if err != nil {
			t.Fatal(err)
		}

		if item, err := c.GetItem(t.Context()); err != nil || item.ID != "a" {
			t.Fatalf("got %+v, %v", item, err)
		}

		if ias := recorded(t); len(ias) != 1 || !sameJSON(t, ias[0].Response.Body, `{"id":"a"}`) {
			t.Errorf("recorded %+v, want the one response", ias)
		}
	})

	t.Run("adds a call it cannot decode once", func(t *testing.T) {
		t.Chdir(t.TempDir())

		c, err := NewClient(WithBaseURL(serve(t, `{"id":"a","new":1}`)), WithBearer("token"), WithRecording)
		if err != nil {
			t.Fatal(err)
		}

		if item, err := c.GetItem(t.Context()); err != nil || item.ID != "a" {
			t.Fatalf("got %+v, %v", item, err)
		}

		if ias := recorded(t); len(ias) != 1 {
			t.Errorf("recorded %d interactions, want 1", len(ias))
		}
	})

	t.Run("to the file asked for, either way round", func(t *testing.T) {
		for _, opts := range [][]ClientOption{
			{WithRecording, WithDebugFile(t.TempDir() + "/recorded.json")},
			{WithDebugFile(t.TempDir() + "/recorded.json"), WithRecording},
		} {
			c, err := NewClient(append(opts, WithBaseURL(serve(t, `{"id":"a"}`)), WithBearer("token"))...)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := c.GetItem(t.Context()); err != nil {
				t.Fatal(err)
			}

			if ias, err := cassette.InteractionsReadFile(c.debugFile); err != nil || len(ias) != 1 {
				t.Errorf("recorded %d interactions to %s, %v", len(ias), c.debugFile, err)
			}
		}
	})

	t.Run("fails if it cannot add the call", func(t *testing.T) {
		file := t.TempDir() + "/file"
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		c, err := NewClient(WithBaseURL(serve(t, `{"id":"a"}`)), WithBearer("token"), WithRecording, WithDebugFile(file+"/recorded.json"))
		if err != nil {
			t.Fatal(err)
		}

		if _, err := c.GetItem(t.Context()); err == nil {
			t.Fatal("got no error, want the one adding the call")
		}
	})
}

func TestDebug_UnknownEnum(t *testing.T) {
	item := func(c *Client) (any, error) { return c.GetItem(t.Context()) }

	for _, tc := range []struct {
		name, body string
		call       func(*Client) (any, error)
		unknown    bool
		// an untagged union picks its alternative by the values its enums list, so it fails strictly
		strictFails bool
	}{
		{"known", `{"id":"a","status":"active","events":[{"kind":"created"}],"labels":{"x":"archived"}}`, item, false, false},
		{"optional left out", `{"id":"a"}`, item, false, false},
		{"member", `{"id":"a","status":"deleted"}`, item, true, false},
		{"in a list", `{"id":"a","events":[{"kind":"created"},{"kind":"moved"}]}`, item, true, false},
		{"in a map", `{"id":"a","labels":{"x":"active","y":"pinned"}}`, item, true, false},
		{"in a list answered", `[{"id":"a"},{"id":"b","status":"deleted"}]`,
			func(c *Client) (any, error) { return c.ListItems(t.Context()) }, true, false},
		{"in an alternative of a union", `{"meow":true,"mood":"sleepy"}`,
			func(c *Client) (any, error) { return c.GetPet(t.Context()) }, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())

			// without debug mode, the value is decoded as it is
			strict, err := NewClient(WithBaseURL(serve(t, tc.body)), WithBearer("token"))
			if err != nil {
				t.Fatal(err)
			}

			if _, err := tc.call(strict); (err != nil) != tc.strictFails {
				t.Fatalf("without debug: %v", err)
			}

			if ias := recorded(t); len(ias) != 0 {
				t.Fatalf("without debug, %d interactions recorded", len(ias))
			}

			c, err := NewClient(WithBaseURL(serve(t, tc.body)), WithBearer("token"), WithDebug)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := tc.call(c); err != nil {
				t.Fatalf("with debug: %v", err)
			}

			switch ias := recorded(t); {
			case !tc.unknown && len(ias) != 0:
				t.Errorf("recorded %d interactions, want none", len(ias))
			case tc.unknown && (len(ias) != 1 || !sameJSON(t, ias[0].Response.Body, tc.body)):
				t.Errorf("recorded %+v, want the one response", ias)
			}
		})
	}
}
