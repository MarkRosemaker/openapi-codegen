// This file is written by hand, not by the generator.
//
// It pins that a request the client sends with a body can be sent again: it has a GetBody that gives what its body
// held, so that the transport can send it again on a new connection, as after a server's GOAWAY. A form whose file can
// be read only once has none, and is sent as before.

package golden

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// resender is a transport that answers each request through mux, with the body it was sent. Before that, it fails the
// test unless GetBody, where the request has one, gives what the body held, twice over.
type resender struct {
	tb      testing.TB
	mux     http.Handler
	getBody bool // whether the last request had a GetBody
}

func (s *resender) RoundTrip(r *http.Request) (*http.Response, error) {
	sent, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	s.getBody = r.GetBody != nil
	if s.getBody {
		for range 2 {
			body, err := r.GetBody()
			if err != nil {
				return nil, err
			}

			again, err := io.ReadAll(body)
			if err != nil {
				return nil, err
			}

			if !bytes.Equal(again, sent) {
				s.tb.Errorf("GetBody gave %q, the body held %q", again, sent)
			}
		}
	}

	r.Body = io.NopCloser(bytes.NewReader(sent))
	w := httptest.NewRecorder()
	s.mux.ServeHTTP(w, r)

	return w.Result(), nil
}

// resent is a [Service] that keeps the chunk and the user it was sent last.
type resent struct {
	chunks

	user User
}

func (s *resent) UpdateUser(_ context.Context, _ string, body User) (*User, error) {
	s.user = body
	return &body, nil
}

func (s *resent) PatchUser(_ context.Context, _ string, body *User) error {
	s.user = *body
	return nil
}

func TestResend(t *testing.T) {
	t.Parallel()

	read := bytes.NewReader([]byte("hello"))
	if _, err := read.Read(make([]byte, 2)); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name    string
		call    func(context.Context, *Client) error
		getBody bool
		user    string
		data    string
	}{
		{"JSON", func(ctx context.Context, c *Client) error {
			_, err := c.UpdateUser(ctx, "u1", User{Name: "Ann"})
			return err
		}, true, "Ann", ""},
		{"optional JSON", func(ctx context.Context, c *Client) error {
			return c.PatchUser(ctx, "u1", &User{Name: "Bea"})
		}, true, "Bea", ""},
		{"a file read again", func(ctx context.Context, c *Client) error {
			return c.SendChunk(ctx, &Chunk{SessionID: "s1", Data: bytes.NewReader([]byte("hello"))})
		}, true, "", "hello"},
		// only what is left of it is sent, every time
		{"a file read partway", func(ctx context.Context, c *Client) error {
			return c.SendChunk(ctx, &Chunk{SessionID: "s1", Data: read})
		}, true, "", "llo"},
		{"no file", func(ctx context.Context, c *Client) error {
			return c.SendChunk(ctx, &Chunk{SessionID: "s1"})
		}, true, "", ""},
		// a reader that can be read only once cannot be sent again, but is sent whole
		{"a file read once", func(ctx context.Context, c *Client) error {
			return c.SendChunk(ctx, &Chunk{SessionID: "s1", Data: struct{ io.Reader }{strings.NewReader("hello")}})
		}, false, "", "hello"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &resent{}
			mux := http.NewServeMux()
			RegisterService(svc, mux, "/v1") // the client's base path

			rt := &resender{tb: t, mux: mux}

			c, err := NewClient(WithHTTPClient(&http.Client{Transport: rt}))
			if err != nil {
				t.Fatal(err)
			}

			if err := tc.call(t.Context(), c); err != nil {
				t.Fatal(err)
			}

			if rt.getBody != tc.getBody {
				t.Errorf("GetBody set: %t, want %t", rt.getBody, tc.getBody)
			}

			if svc.user.Name != tc.user || svc.data != tc.data {
				t.Errorf("got user %q and file %q, want %q and %q", svc.user.Name, svc.data, tc.user, tc.data)
			}
		})
	}

	// the file is left where it was, as a caller sending it again would want
	if read.Len() != 3 {
		t.Errorf("the file read partway has %d bytes left, want 3", read.Len())
	}
}
