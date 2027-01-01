// This file is written by hand, not by the generator.
//
// It pins that a binary body is sent as it is, not as JSON, with the media type declared or chosen and the length it
// tells or is given, and with a GetBody where it can be read again.

package golden

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/api/send"
)

// assets is a [Service] that keeps the last asset it was sent, and its media type.
type assets struct {
	UnimplementedService

	contentType, got string
	none             bool
}

func (s *assets) ReplaceAsset(ctx context.Context, body io.Reader) error {
	if s.none = body == nil; s.none {
		return nil
	}

	return s.UploadAsset(ctx, "", body)
}

func (s *assets) UploadAsset(_ context.Context, contentType string, body io.Reader) error {
	b, err := io.ReadAll(body)
	s.contentType, s.got = contentType, string(b)

	return err
}

func TestRawBody(t *testing.T) {
	t.Parallel()

	once := io.MultiReader(strings.NewReader("raw bytes"))

	for name, tc := range map[string]struct {
		call        func(context.Context, *Client) error
		contentType string
		getBody     bool
	}{
		"declared type": {func(ctx context.Context, c *Client) error {
			return c.ReplaceAsset(ctx, strings.NewReader("raw bytes"))
		}, "application/octet-stream", true},
		"chosen type, length given": {func(ctx context.Context, c *Client) error {
			return c.UploadAsset(ctx, "image/png", send.WithLength(once, 9))
		}, "image/png", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			svc := &assets{}
			mux := http.NewServeMux()
			RegisterService(svc, mux, "/v1") // the client's base path

			rt := &resender{tb: t, mux: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if ct := r.Header.Get("Content-Type"); ct != tc.contentType || r.ContentLength != 9 {
					t.Errorf("sent as %q, length %d", ct, r.ContentLength)
				}

				mux.ServeHTTP(w, r)
			})}

			c, err := NewClient(WithHTTPClient(&http.Client{Transport: rt}))
			if err != nil {
				t.Fatal(err)
			}

			if err := tc.call(t.Context(), c); err != nil {
				t.Fatal(err)
			}

			if svc.got != "raw bytes" || rt.getBody != tc.getBody {
				t.Errorf("sent %q, GetBody set: %t", svc.got, rt.getBody)
			}
		})
	}
}

// The server passes on the media type and no body where there is none; the client refuses to leave out what is needed.
func TestRawBody_LeftOut(t *testing.T) {
	t.Parallel()

	svc := &assets{}
	mux := http.NewServeMux()
	RegisterService(svc, mux, "/v1")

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

	if err := c.UploadAsset(t.Context(), "image/png", strings.NewReader("")); err != nil || svc.contentType != "image/png" {
		t.Errorf("served as %q, %v", svc.contentType, err)
	}

	if err := c.ReplaceAsset(t.Context(), nil); err != nil || !svc.none {
		t.Errorf("a body left out reached the server: %t, %v", !svc.none, err)
	}

	if err := c.UploadAsset(t.Context(), "image/png", nil); err == nil {
		t.Error("want an error without a body")
	}

	if err := c.UploadAsset(t.Context(), "", strings.NewReader("raw bytes")); err == nil {
		t.Error("want an error without a media type")
	}
}
