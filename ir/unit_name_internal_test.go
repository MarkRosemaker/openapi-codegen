package ir

import (
	"slices"
	"testing"
)

func TestDropUnits(t *testing.T) {
	t.Parallel()

	fields := []Field{
		{Name: "PostedAtMs", JSONName: "postedAtMs", Type: "time.Time", IsUnixMilli: true},
		{Name: "UpdatedAtMs", JSONName: "updated_at_ms", Type: "*time.Time", IsUnixMilli: true, IsUnixText: true},
		{Name: "CreatedAtSeconds", JSONName: "createdAtSeconds", Type: "time.Time", IsUnix: true},
		{Name: "FirstTradeDateMilliseconds", JSONName: "firstTradeDateMilliseconds", Type: "[]time.Time", IsUnixMilli: true},
		{Name: "TimeoutSec", JSONName: "timeoutSec", Type: "time.Duration"},
		{Name: "DwellMs", JSONName: "dwellMs", Type: "*time.Duration", IsUnixMilli: true},
		// keep their names: another field has it without the unit, x-go-name named it, its name says another unit
		// than it is written in, it is RFC 3339, the unit is no word of its own, or nothing is left
		{Name: "EndTimeMs", JSONName: "endTimeMs", Type: "time.Time", IsUnixMilli: true},
		{Name: "EndTime", JSONName: "endTime", Type: "time.Time"},
		{Name: "Shown", JSONName: "shownAtMs", Type: "time.Time", IsUnixMilli: true},
		{Name: "LagSec", JSONName: "lagSec", Type: "time.Duration", IsUnixMilli: true},
		{Name: "SeenAtSec", JSONName: "seenAtSec", Type: "time.Time"},
		{Name: "Items", JSONName: "items", Type: "time.Duration"},
		{Name: "TOTALSECS", JSONName: "TOTALSECS", Type: "time.Duration"},
		{Name: "Ms", JSONName: "ms", Type: "time.Duration", IsUnixMilli: true},
		{Name: "Sec", JSONName: "Sec", Type: "time.Duration"},
		{Name: "CountMs", JSONName: "countMs", Type: "int"},
	}

	dropUnits(fields)

	got := make([]string, len(fields))
	for i, f := range fields {
		got[i] = f.Name
	}

	want := []string{
		"PostedAt", "UpdatedAt", "CreatedAt", "FirstTradeDate", "Timeout", "Dwell",
		"EndTimeMs", "EndTime", "Shown", "LagSec", "SeenAtSec", "Items", "TOTALSECS", "Ms", "Sec",
		"CountMs",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
