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
