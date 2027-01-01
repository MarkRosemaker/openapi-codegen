// This file is written by hand, not by the generator.
//
// It pins what x-clearable lets a request body say: that a member is left out, empty or null, each apart.

package lenient

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api"
	"github.com/go-api-libs/api/apitest"
)

func TestClearable(t *testing.T) {
	t.Parallel()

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

	c, err := NewClient(WithBaseURL(u), WithBearer("token"))
	if err != nil {
		t.Fatal(err)
	}

	for want, body := range map[string]EventPatch{
		`{"owner":null}`: {},
		`{"title":"","milestone":null,"owner":""}`:  {Title: new(""), Milestone: api.Null[int](), Owner: api.NotNull("")},
		`{"milestone":0,"state":null,"owner":null}`: {Milestone: api.NotNull(0), State: api.Null[EventPatchState]()},
	} {
		if err := c.PatchEvent(t.Context(), body); err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("sent %s, want %s", got, want)
		}

		var back EventPatch
		if err := json.Unmarshal([]byte(got), &back, jsonOpts); err != nil {
			t.Fatal(err)
		}

		if again, err := json.Marshal(back, jsonOpts); err != nil || string(again) != want {
			t.Errorf("read back, %s encodes as %s, %v", want, again, err)
		}
	}

	if err := c.PatchEvent(t.Context(), EventPatch{State: api.NotNull(EventPatchState("new"))}); !errors.Is(err, api.ErrUnknownEnumValue) {
		t.Errorf("a value the enum does not list: got %v", err)
	}
}

// A response that holds such a type still has debug mode record a value its enum does not list.
func TestClearable_UnknownEnum(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]int{
		`{"id":"1","set":{"owner":null,"state":null}}`:  0,
		`{"id":"1","set":{"owner":null,"state":"new"}}`: 1,
	} {
		file := filepath.Join(t.TempDir(), "interactions.json")

		c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "application/json", []byte(body))), WithDebugFile(file))
		if err != nil {
			t.Fatal(err)
		}

		if _, err := c.GetEvent(t.Context()); err != nil {
			t.Fatal(err)
		}

		if ias, _ := cassette.InteractionsReadFile(file); len(ias) != want {
			t.Errorf("%s: recorded %d calls, want %d", body, len(ias), want)
		}
	}
}
