package goldentest_test

import (
	"encoding/json/v2"
	"net/url"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/testdata/golden/pkg/golden"
)

// TestJSONOptions reads and writes a type outside the client and the server with the package's options: a URL is a
// string, as the API sends it.
func TestJSONOptions(t *testing.T) {
	link := url.URL{Scheme: "https", Host: "example.com", Path: "/a"}

	b, err := json.Marshal(golden.Schedule{Link: link}, golden.JSONOptions())
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}

	if got["link"] != "https://example.com/a" {
		t.Errorf("link = %v, want the URL as a string", got["link"])
	}

	var s golden.Schedule
	if err := json.Unmarshal(b, &s, golden.JSONOptions()); err != nil {
		t.Fatal(err)
	}

	if s.Link != link {
		t.Errorf("read back %v, want %v", s.Link, link)
	}
}
