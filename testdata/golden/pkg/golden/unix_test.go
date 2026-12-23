// This file is written by hand, not by the generator.
//
// It pins how dates and date-times that are unix time, in seconds or milliseconds, as integers or as strings of them,
// are written among those that are strings: each as its own schema says, also through an embedded part and where a request leaves members out.

package golden

import (
	"encoding/json/v2"
	"reflect"
	"testing"
	"time"

	"cloud.google.com/go/civil"
)

func TestUnix_AmongStrings(t *testing.T) {
	t.Parallel()

	day := civil.Date{Year: 2025, Month: time.September, Day: 30}
	created := time.Date(2025, 9, 30, 12, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		name string
		in   any
		opts json.Options
		want string
	}{
		{
			name: "own fields",
			in:   DateWrapper{Raw: day, Fmt: "2025-09-30"},
			opts: jsonOpts,
			want: `{"raw":1759190400,"fmt":"2025-09-30"}`,
		},
		{
			name: "a time in unix milliseconds keeps its milliseconds",
			in:   DateWrapper{Raw: day, Fmt: "2025-09-30", SeenAt: time.UnixMilli(1795464914123)},
			opts: jsonOpts,
			want: `{"raw":1759190400,"fmt":"2025-09-30","seenAt":1795464914123}`,
		},
		{
			name: "unix time as text, in seconds and in milliseconds",
			in: DateWrapper{
				Raw: day, Fmt: "2025-09-30", PostedAt: time.Unix(1795464914, 0), EditedAt: time.UnixMilli(1795464914123),
			},
			opts: jsonOpts,
			want: `{"raw":1759190400,"fmt":"2025-09-30","postedAt":"1795464914","editedAt":"1795464914123"}`,
		},
		{
			name: "a member that is unix time as text in one schema stays RFC 3339 in another",
			in:   Visit{SeenAt: time.Unix(1795464914, 0), PostedAt: time.Unix(1795464914, 0).UTC()},
			opts: jsonOpts,
			want: `{"seenAt":1795464914,"postedAt":"2026-11-23T20:15:14Z"}`,
		},
		{
			name: "a string date-time stays a string",
			in:   Meta{Created: created, Expires: day},
			opts: jsonOpts,
			want: `{"created":"2025-09-30T12:00:00Z","expires":1759190400}`,
		},
		{
			name: "through an embedded part",
			in:   Note{Meta: Meta{Created: created, Expires: day}, Note: "n"},
			opts: jsonOpts,
			want: `{"created":"2025-09-30T12:00:00Z","expires":1759190400,"note":"n"}`,
		},
		{
			name: "a request leaves readOnly out",
			in:   Note{Meta: Meta{Created: created, Expires: day}, Note: "n"},
			opts: jsonOptsRequest,
			want: `{"expires":1759190400,"note":"n"}`,
		},
		{
			name: "an unset optional date is left out",
			in:   Meta{Created: created},
			opts: jsonOpts,
			want: `{"created":"2025-09-30T12:00:00Z"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			b, err := json.Marshal(tc.in, tc.opts)
			if err != nil {
				t.Fatal(err)
			}

			if string(b) != tc.want {
				t.Fatalf("got %s, want %s", b, tc.want)
			}

			if tc.opts == jsonOptsRequest {
				return // what it left out does not come back
			}

			back := reflect.New(reflect.TypeOf(tc.in))
			if err := json.Unmarshal(b, back.Interface(), jsonOpts); err != nil {
				t.Fatal(err)
			}

			if got := back.Elem().Interface(); !reflect.DeepEqual(got, tc.in) {
				t.Errorf("read back %+v, want %+v", got, tc.in)
			}
		})
	}
}
