// This file is written by hand, not by the generator.
//
// It pins what x-ignore-unknown-members makes the client do with a member the specification does not know: ignore it,
// choosing a union's alternative all the same, and, in debug mode, record the call as any client does.

package lenient

import (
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
