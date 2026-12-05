// This file is written by hand, not by the generator.
//
// It pins what the client decodes from an HTML page marked x-json-ld: the JSON-LD its script elements hold, in page
// order, each item into the type its @type pins, and not the page itself.

package golden

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/go-api-libs/api/apitest"
)

func TestGetProfile_JSONLD(t *testing.T) {
	t.Parallel()

	page := `<!DOCTYPE html><html><head><title>Alice</title>
<script type="application/ld+json">{"@type":"ProfilePage","mainEntity":{"name":"Alice"}}</script></head>
<body><script>var notData = 1</script>
<script type="application/ld+json">[{"@type":"VideoObject","name":"A walk"},{"@type":"VideoObject","name":"A swim"}]</script>
</body></html>`

	c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "text/html; charset=utf-8", []byte(page))))
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.GetProfile(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := LinkedData{
		{ProfilePage: &ProfilePage{Type: "ProfilePage", MainEntity: &MainEntity{Name: "Alice"}}},
		{VideoObject: &VideoObject{Type: "VideoObject", Name: "A walk"}},
		{VideoObject: &VideoObject{Type: "VideoObject", Name: "A swim"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
