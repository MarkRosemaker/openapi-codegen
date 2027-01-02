// This file is written by hand, not by the generator.
//
// It pins what a client generated in debug mode does with a member the specification does not know: ignore it, choosing
// a union's alternative all the same, and, given a debug file, record the call too. Nothing else is forgiven.

package lenient

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api/apitest"
)

func TestIgnoreUnknownMembers(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"nowhere in the union": `{"id":"1","change":{"by":"ann","to":"b"},"new":1}`,
		"in the union":         `{"id":"1","change":{"by":"ann","to":"b","new":1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base := apitest.BodyServer(t, http.StatusOK, "application/json", []byte(body))
			file := filepath.Join(t.TempDir(), "interactions.json")

			for _, opts := range [][]ClientOption{{}, {WithDebugFile(file)}} {
				c, err := NewClient(append(opts, WithBaseURL(base))...)
				if err != nil {
					t.Fatal(err)
				}

				out, err := c.GetEvent(t.Context())
				if err != nil {
					t.Fatal(err)
				}

				if c := out.Change; c.Edited != nil || c.Moved == nil || *c.Moved != (Moved{By: "ann", To: "b"}) {
					t.Errorf("got %+v, want the alternative that declares both members", c)
				}
			}

			if ias, err := cassette.InteractionsReadFile(file); err != nil || len(ias) != 1 {
				t.Errorf("recorded %d calls, %v, want the one made in debug mode", len(ias), err)
			}
		})
	}
}

func TestIgnoreUnknownMembers_NothingElse(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"a wrong type":               `{"id":1}`,
		"a wrong type in a union":    `{"id":"1","change":{"by":"ann","to":1,"new":1}}`,
		"two alternatives that fit":  `{"id":"1","change":{"by":"ann"}}`,
		"the same, and a new member": `{"id":"1","change":{"by":"ann","new":1}}`,
	} {
		c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "application/json", []byte(body))))
		if err != nil {
			t.Fatal(err)
		}

		if out, err := c.GetEvent(t.Context()); err == nil {
			t.Errorf("%s: decoded %+v", name, out)
		}
	}
}

// The replay tests set strict, so that a recording that holds more than the specification says fails them.
func TestStrict(t *testing.T) {
	t.Parallel()

	c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "application/json", []byte(`{"id":"1","new":1}`))))
	if err != nil {
		t.Fatal(err)
	}

	c.strict = true

	if _, err := c.GetEvent(t.Context()); !errors.Is(err, json.ErrUnknownName) {
		t.Errorf("got %v, want the unknown member refused", err)
	}
}
