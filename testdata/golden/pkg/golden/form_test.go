// This file is written by hand, not by the generator.
//
// It pins that a form the client sends reaches the server as it was given: each member set a part of its own, the
// file read from its part, and a member left out not sent at all.

package golden

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-api-libs/api/apitest"
)

// chunks is a [Service] that keeps the last chunk it was sent, and what its file held.
type chunks struct {
	Service

	got  Chunk
	data string
}

func (s *chunks) SendChunk(_ context.Context, body *Chunk) error {
	s.got = *body

	data, err := io.ReadAll(body.Data)
	s.data = string(data)

	return err
}

func TestSendChunk_Form(t *testing.T) {
	t.Parallel()

	svc := &chunks{}
	mux := http.NewServeMux()
	RegisterService(svc, mux, "/v1") // the client's base path

	c, err := NewClient(WithHTTPClient(&http.Client{Transport: apitest.RoundTripFunc(
		func(r *http.Request) (*http.Response, error) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)

			return w.Result(), nil
		},
	)}))
	if err != nil {
		t.Fatal(err)
	}

	size := 5
	if err := c.SendChunk(t.Context(), &Chunk{SessionID: "s1", Offset: 1 << 40, Size: &size, Data: strings.NewReader("hello")}); err != nil {
		t.Fatal(err)
	}

	if got := svc.got; got.SessionID != "s1" || got.Offset != 1<<40 || got.Size == nil || *got.Size != size {
		t.Errorf("got %+v", got)
	}

	if svc.data != "hello" {
		t.Errorf("got file %q, want %q", svc.data, "hello")
	}

	if err := c.SendChunk(t.Context(), &Chunk{SessionID: "s2"}); err != nil {
		t.Fatal(err)
	}

	if svc.got.Size != nil {
		t.Errorf("a size left out arrived as %d", *svc.got.Size)
	}

	if svc.data != "" {
		t.Errorf("no file arrived as %q, want an empty one", svc.data)
	}
}
