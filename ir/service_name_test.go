package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestDocument_ServiceName(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		types []string
		want  string
	}{
		{nil, "Service"},
		{[]string{"Project"}, "Service"},
		{[]string{"Service"}, "Server"},
		{[]string{"Service", "Server"}, "API"},
		{[]string{"Service", "Server", "API"}, "ServiceInterface"},
	} {
		doc := &ir.Document{}
		for _, name := range tc.types {
			doc.Schemas = append(doc.Schemas, ir.Schema{Name: name})
		}

		if got := doc.ServiceName(); got != tc.want {
			t.Errorf("types %v: got %q, want %q", tc.types, got, tc.want)
		}
	}
}
