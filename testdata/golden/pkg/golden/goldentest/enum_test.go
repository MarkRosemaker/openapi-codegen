package goldentest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden/goldentest"
	"github.com/go-api-libs/api"
)

// schedules counts the schedules it is sent.
type schedules struct {
	golden.UnimplementedService
	sent *int
}

func (s schedules) CreateSchedule(_ context.Context, body golden.Schedule) (*golden.CreateScheduleCreated, error) {
	*s.sent++
	return &golden.CreateScheduleCreated{Schedule: body}, nil
}

// A value of an enum the specification does not list never leaves the client; one it lists does.
func TestRequestEnum(t *testing.T) {
	t.Parallel()

	var sent int
	c := goldentest.NewClient(t, schedules{sent: &sent})

	if _, err := c.CreateSchedule(t.Context(), golden.Schedule{Format: "xlsx"}); !errors.Is(err, api.ErrUnknownEnumValue) {
		t.Fatalf("got %v, want %v", err, api.ErrUnknownEnumValue)
	}

	if sent != 0 {
		t.Fatalf("sent %d schedules, want none", sent)
	}

	if _, err := c.CreateSchedule(t.Context(), golden.Schedule{Format: golden.ScheduleFormatPDF}); err != nil {
		t.Fatal(err)
	}

	if sent != 1 {
		t.Fatalf("sent %d schedules, want 1", sent)
	}
}
