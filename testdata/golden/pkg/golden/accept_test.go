// This file is written by hand, not by the generator.
//
// It pins what a client asks for: the one media type an operation answers in, and where it answers in several, the
// one the caller chooses.

package golden

import (
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/go-api-libs/api/apitest"
)

func TestAccept(t *testing.T) {
	t.Parallel()

	var got []string

	c, err := NewClient(WithHTTPClient(&http.Client{Transport: apitest.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r.Header["Accept"]
		return nil, io.EOF
	})}))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		call func() error
		want []string
	}{
		{"JSON", func() error { _, err := c.GetPage(t.Context(), "1"); return err }, []string{"application/json"}},
		{"a page", func() error { _, err := c.GetProfile(t.Context()); return err }, []string{"text/html"}},
		{"a file", func() error { _, err := c.DownloadReport(t.Context(), ScheduleFormatCsv); return err }, nil},
		{"text", func() error { _, err := c.GetStatus(t.Context()); return err }, nil},
		{"several, none chosen", func() error { _, err := c.GetExport(t.Context(), nil); return err }, nil},
		{"several, one chosen", func() error { _, err := c.GetExport(t.Context(), &GetExportParams{Accept: "text/csv"}); return err }, []string{"text/csv"}},
	} {
		if err := tt.call(); err == nil {
			t.Fatalf("%s: no error", tt.name)
		}

		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: asked for %q, want %q", tt.name, got, tt.want)
		}
	}
}
