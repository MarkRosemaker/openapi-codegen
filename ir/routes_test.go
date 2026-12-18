package ir

import "testing"

// conflict is what an http.ServeMux refuses: a path in common, and neither pattern the more specific.
func TestConflict(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"challenges/{id}/members", "challenges/groups/{id}", true},
		{"challenges/groups/{id}", "challenges/{id}", false},     // another length
		{"challenges/groups/{id}", "challenges/{id}/{x}", false}, // the first is more specific
		{"challenges/groups/a", "challenges/users/{id}", false},  // no path in common
		{"a/{x}", "a/{x}", false},                                // the same: the mux reports it, not this
	} {
		a, b := splitPath(tc.a), splitPath(tc.b)
		if got := conflict(a, b); got != tc.want {
			t.Errorf("conflict(%s, %s) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func splitPath(p string) []string {
	var out []string

	start := 0
	for i := 0; i <= len(p); i++ {
		if i == len(p) || p[i] == '/' {
			out = append(out, p[start:i])
			start = i + 1
		}
	}

	return out
}

// overlap is whether two patterns match a path in common, a rest wildcard taking what is left.
func TestOverlap(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"quotes/{symbol_segment}", "quotes/latest.json", true},
		{"quotes/{symbol_segment}", "{major_segment}/items", true},
		{"files/{path...}", "{s0}/{s1}", true},
		{"files/{path...}", "pages/{id}", false},
		{"a/b", "a/b/c", false},
		{"{x}", "a/b", false},
	} {
		if got := overlap(splitPath(tc.a), splitPath(tc.b)); got != tc.want {
			t.Errorf("overlap(%s, %s) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// A segment holding a parameter beside literal text is matched whole, and two parameters in one fail.
func TestPartialSegments(t *testing.T) {
	op := Operation{PathTemplate: "/quotes/{symbol}.json"}
	if got, want := op.ServePattern(), "/quotes/{symbol_segment}"; got != want {
		t.Errorf("ServePattern = %q, want %q", got, want)
	}

	if got := op.PartialSegments(); len(got) != 1 || got[0].Param != "symbol" || got[0].Suffix != ".json" || got[0].Prefix != "" {
		t.Errorf("PartialSegments = %+v", got)
	}

	if err := checkSegments("/range/{from}-{to}"); err == nil {
		t.Error("two parameters in one segment: no error")
	}
}
