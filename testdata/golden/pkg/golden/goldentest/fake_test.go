package goldentest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden/goldentest"
	"github.com/go-api-libs/api"
	"github.com/go-api-libs/api/server"
)

// fake answers the operations the test calls; the rest it leaves to golden.UnimplementedService.
type fake struct {
	golden.UnimplementedService

	asked []string
}

func (f *fake) GetRanges(context.Context) ([]string, error) {
	return []string{"a", "b"}, nil
}

func (f *fake) GetPage(_ context.Context, pageID string) (*golden.Page, error) {
	f.asked = append(f.asked, pageID)
	return nil, &server.Reply{Code: http.StatusNotFound, Body: golden.Problem{Message: "no page " + pageID}}
}

func TestFake(t *testing.T) {
	t.Parallel()

	f := &fake{}
	c := goldentest.NewClient(t, f)

	t.Run("an operation the fake implements", func(t *testing.T) {
		got, err := c.GetRanges(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		if len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("GetRanges = %q, want [a b]", got)
		}
	})

	t.Run("the API's own error", func(t *testing.T) {
		_, err := c.GetPage(t.Context(), "p1")

		p, ok := errors.AsType[*golden.Problem](err)
		if !ok {
			t.Fatalf("GetPage error = %v, want the API's Problem", err)
		}

		if p.Message != "no page p1" {
			t.Errorf("Message = %q, want %q", p.Message, "no page p1")
		}

		if len(f.asked) != 1 || f.asked[0] != "p1" {
			t.Errorf("the fake was asked for %q, want [p1]", f.asked)
		}
	})

	t.Run("an operation the fake leaves out", func(t *testing.T) {
		_, err := c.ListPeople(t.Context())

		e, ok := errors.AsType[*api.Error](err)
		if !ok || e.StatusCode() != http.StatusNotImplemented {
			t.Fatalf("ListPeople error = %v, want 501 Not Implemented", err)
		}
	})
}
