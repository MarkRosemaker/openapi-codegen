package ir_test

import (
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

// A flag at the root that is no boolean, as "true", fails generation, rather than read as unset.
func TestFromDocument_rootFlagNoBoolean(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromReader(strings.NewReader(`{"openapi":"3.1.0","info":{"title":"T","version":"1"},"paths":{"/a":{"get":{"operationId":"a","responses":{"204":{"description":"ok"}}}}},"x-ignore-unknown-members":"true"}`))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ir.FromDocument(doc, "t", "", false, false); err == nil || !strings.Contains(err.Error(), ir.ExtensionIgnoreUnknown) {
		t.Errorf("got %v, want an error naming %s", err, ir.ExtensionIgnoreUnknown)
	}
}
