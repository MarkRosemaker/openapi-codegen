package goldentest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden/goldentest"
)

// quotes answers with what it was asked for.
type quotes struct{ golden.UnimplementedService }

func (quotes) GetQuote(_ context.Context, symbol string) (*string, error) { return &symbol, nil }

func (quotes) GetLatestQuote(context.Context) (*string, error) { return new("latest"), nil }

func (quotes) ListVersionItems(_ context.Context, major int) (*int, error) { return &major, nil }

// A parameter beside literal text in its segment is read back from it.
func TestPartialSegments(t *testing.T) {
	t.Parallel()

	c := goldentest.NewClient(t, quotes{})

	if got, err := c.GetQuote(t.Context(), "MSTR"); err != nil || *got != "MSTR" {
		t.Errorf("GetQuote = %v, %v; want MSTR", got, err)
	}

	if got, err := c.GetLatestQuote(t.Context()); err != nil || *got != "latest" {
		t.Errorf("GetLatestQuote = %v, %v; want latest, the literal segment beside it", got, err)
	}

	if got, err := c.ListVersionItems(t.Context(), 2); err != nil || *got != 2 {
		t.Errorf("ListVersionItems = %v, %v; want 2", got, err)
	}

	mux := http.NewServeMux()
	golden.RegisterService(quotes{}, mux, "")

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/quotes/MSTR", http.StatusNotFound},  // without its suffix
		{"/quotes/.json", http.StatusNotFound}, // the suffix alone
		{"/2/items", http.StatusNotFound},      // without its prefix
		{"/vx/items", http.StatusBadRequest},   // the prefix, but no integer
		{"/quotes/MSTR.json", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

		if rec.Code != tc.want {
			t.Errorf("GET %s: got %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}
