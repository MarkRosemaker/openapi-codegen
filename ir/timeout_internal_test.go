package ir

import (
	"encoding/json/jsontext"
	"testing"
	"time"
)

func TestReadTimeoutExt(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ext     string
		want    time.Duration
		wantErr bool
	}{
		{"", 0, false},
		{`{"x-other":1}`, 0, false},
		{`{"x-timeout":"30s"}`, 30 * time.Second, false},
		{`{"x-timeout":"1m30s"}`, 90 * time.Second, false},
		{`{"x-timeout":30}`, 0, true},
		{`{"x-timeout":"soon"}`, 0, true},
		{`{"x-timeout":"0s"}`, 0, true},
	} {
		got, err := readTimeoutExt(jsontext.Value(tc.ext))
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("%s: got %v, %v; want %v, error %v", tc.ext, got, err, tc.want, tc.wantErr)
		}
	}
}
