package goldentest_test

import (
	"context"
	"slices"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden/goldentest"
)

// trials answers each of two operations whose patterns a ServeMux refuses together with what it was asked for.
type trials struct{ golden.UnimplementedService }

func (trials) ListTrialMembers(_ context.Context, id string) ([]string, error) {
	return []string{"members of " + id}, nil
}

func (trials) ListActiveTrials(_ context.Context, owner string) ([]string, error) {
	return []string{"active of " + owner}, nil
}

// A path both patterns match goes to the more specific, and each gets its own path parameter.
func TestRouteGroup(t *testing.T) {
	t.Parallel()

	c := goldentest.NewClient(t, trials{})

	for _, tc := range []struct {
		name string
		call func() ([]string, error)
		want string
	}{
		{"members", func() ([]string, error) { return c.ListTrialMembers(t.Context(), "t1") }, "members of t1"},
		{"active", func() ([]string, error) { return c.ListActiveTrials(t.Context(), "ana") }, "active of ana"},
		// /trials/active/members matches both: the literal "active" is the earlier difference, so it is an owner
		{"both match", func() ([]string, error) { return c.ListActiveTrials(t.Context(), "members") }, "active of members"},
	} {
		got, err := tc.call()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}

		if !slices.Equal(got, []string{tc.want}) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// functions records which of two operations at one path, told apart by the function their keys fix, it was asked for.
type functions struct {
	golden.UnimplementedService
	called *[]string
}

func (q functions) GetGlobalQuote(_ context.Context, params golden.GetGlobalQuoteParams) error {
	*q.called = append(*q.called, "quote of "+params.Symbol)
	return nil
}

func (q functions) GetOverview(_ context.Context, params golden.GetOverviewParams) (*golden.Overview, error) {
	*q.called = append(*q.called, "overview of "+params.Symbol)
	return &golden.Overview{}, nil
}

// Each call reaches its own operation, though both are at /query: the server routes on the function the client sends.
func TestRouteByQuery(t *testing.T) {
	t.Parallel()

	var called []string

	c := goldentest.NewClient(t, functions{called: &called})

	if _, err := c.GetOverview(t.Context(), golden.GetOverviewParams{Symbol: "IBM"}); err != nil {
		t.Fatal(err)
	}

	if err := c.GetGlobalQuote(t.Context(), golden.GetGlobalQuoteParams{Symbol: "MSFT"}); err != nil {
		t.Fatal(err)
	}

	if want := []string{"overview of IBM", "quote of MSFT"}; !slices.Equal(called, want) {
		t.Errorf("got %q, want %q", called, want)
	}
}
