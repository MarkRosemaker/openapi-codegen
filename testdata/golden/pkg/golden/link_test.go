// This file is written by hand, not by the generator.
//
// It pages through the lists whose responses name the next page by a Link header: a bare one, and one an object holds.
// How a link is read is tested in go-api-libs/api/paging.

package golden

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-api-libs/api/server"
)

// reports is a fake that answers ListReports in two pages, naming the second by link.
type reports struct {
	UnimplementedService

	link string
}

func (f reports) ListReports(_ context.Context, params ListReportsParams) (Reports, error) {
	if params.Cursor == "2" {
		return Reports{"c"}, nil
	}

	return nil, &server.Reply{Code: http.StatusOK, Body: Reports{"a", "b"}, Header: http.Header{"Link": {f.link}}}
}

// fake is a client of a server that answers with svc, and the URIs and X-Version headers of the requests it got.
func fake(t *testing.T, svc Service) (*Client, *[]string) {
	t.Helper()

	var got []string

	mux := http.NewServeMux()
	RegisterService(svc, mux, "")

	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.RequestURI+" "+r.Header.Get("X-Version"))
		mux.ServeHTTP(w, r)
	}), &got
}

func TestListReportsAll(t *testing.T) {
	t.Parallel()

	const next = "/reports?cursor=2&since=2026-01-01T00:00:00Z"

	c, got := fake(t, reports{link: `<` + next + `>; rel="next", </reports>; rel="first"`})
	params := ListReportsParams{Since: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), XVersion: "7"}

	var all []string

	for r, err := range c.ListReportsAll(t.Context(), params) {
		if err != nil {
			t.Fatal(err)
		}

		all = append(all, r)
	}

	if !slices.Equal(all, []string{"a", "b", "c"}) {
		t.Errorf("got %v, want a, b, c", all)
	}

	// the link says all of the query, and the headers are the caller's for each page
	if want := []string{"/reports?since=2025-01-01T00%3A00%3A00Z 7", next + " 7"}; !slices.Equal(*got, want) {
		t.Errorf("requested %q, want %q", *got, want)
	}
}

// A link to another host ends the list with an error, after the page that gave it, and nothing is sent there.
func TestListReportsPages_OtherHost(t *testing.T) {
	t.Parallel()

	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the client followed a link to another host")
	}))
	defer other.Close()

	c, _ := fake(t, reports{link: `<` + other.URL + `/reports>; rel="next"`})

	var (
		pages int
		last  error
	)

	for _, err := range c.ListReportsPages(t.Context(), ListReportsParams{Since: time.Now(), XVersion: "7"}) {
		if last = err; err == nil {
			pages++
		}
	}

	if pages != 1 || last == nil || !strings.Contains(last.Error(), other.Listener.Addr().String()) {
		t.Errorf("got %d pages, %v; want one, then an error naming the host", pages, last)
	}
}

func TestListPeopleAll(t *testing.T) {
	t.Parallel()

	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.RawQuery == "" {
			w.Header().Set("Link", `<?page=2>; rel="next"`)
		}

		_, _ = w.Write([]byte(`{"results":[{"object":"group","id":"00000000-0000-0000-0000-000000000001","name":"Admins"}]}`))
	})

	people := 0
	for _, err := range c.ListPeopleAll(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}

		people++
	}

	if people != 2 {
		t.Errorf("got %d people, want one from each of 2 pages", people)
	}
}
