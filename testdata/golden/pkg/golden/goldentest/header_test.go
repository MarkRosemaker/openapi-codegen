package goldentest_test

import (
	"context"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden/goldentest"
)

// pings keeps the header parameters it is sent.
type pings struct {
	golden.UnimplementedService
	got *golden.PingParams
}

func (p pings) Ping(_ context.Context, params golden.PingParams) error {
	*p.got = params
	return nil
}

// The server reads header parameters for the service, as the client sends them, and a query parameter whose name no
// Go name can hold, as query[email].
func TestHeaderParams(t *testing.T) {
	t.Parallel()

	var got golden.PingParams
	c := goldentest.NewClient(t, pings{got: &got})

	want := golden.PingParams{XRequestID: 7, XTrace: "trace-1", QueryEmail: "ana@example.com"}
	if err := c.Ping(t.Context(), want); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("the service got %+v, want %+v", got, want)
	}
}
