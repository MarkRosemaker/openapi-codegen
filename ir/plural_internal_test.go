package ir

import "testing"

// A list's name is the plural of its items', as openapi-flatten makes it, or theirs and List where the word takes no s.
func TestPlural(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"Order": "Orders", "Entry": "Entries", "Day": "Days", "Status": "Statuses", "Box": "Boxes", "Waltz": "Waltzes",
		"Match": "Matches", "Wish": "Wishes", "UUID": "UUIDs",
	} {
		if got := plural(name); got != want {
			t.Errorf("plural(%q) = %q, want %q", name, got, want)
		}
	}

	for name, want := range map[string]bool{"Any": true, "Media": true, "PageWithChildren": true, "Company": false, "Int": false} {
		if got := takesNoS(name); got != want {
			t.Errorf("takesNoS(%q) = %v, want %v", name, got, want)
		}
	}
}
