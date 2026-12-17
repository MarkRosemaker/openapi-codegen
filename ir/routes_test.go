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
