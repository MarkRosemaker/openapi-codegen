package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

// A schema whose type does not say what its keywords do is read by these, and one whose alternatives only say which of
// its members are required stays what it was.
func TestFromDocument_shapes(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {"/all": {"get": {"operationId": "getAll", "responses": {
    "200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/All"}}}}
  }}}},
  "components": {"schemas": {
    "All": {"type": "object", "properties": {
      "one": {"$ref": "#/components/schemas/One"},
      "any": {"$ref": "#/components/schemas/Any"},
      "null": {"type": ["object", "null"], "oneOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]},
      "untyped": {"$ref": "#/components/schemas/Untyped"},
      "inline": {"properties": {"x": {"type": "string"}}},
      "either": {"$ref": "#/components/schemas/Either"}
    }},
    "One": {"type": "object", "oneOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]},
    "Any": {"type": "object", "anyOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]},
    "A": {"type": "object", "required": ["a"], "properties": {"a": {"type": "string"}}},
    "B": {"type": "object", "required": ["b"], "properties": {"b": {"type": "string"}}},
    "Untyped": {"properties": {"c": {"type": "string"}}},
    "Either": {"type": "object", "anyOf": [{"required": ["a"]}, {"required": ["b"]}]}
  }}
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "t", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if f := schemaNamed(t, irDoc, "All").Fields[2]; schemaNamed(t, irDoc, f.Type).Kind != ir.SchemaKindUnion {
		t.Errorf("a union that may be null is %s", f.Type)
	}

	for name, want := range map[string]ir.SchemaKind{
		"One": ir.SchemaKindUnion, "Any": ir.SchemaKindUnion, "Untyped": ir.SchemaKindStruct, "Either": ir.SchemaKindStruct,
	} {
		if s := schemaNamed(t, irDoc, name); s.Kind != want || want == ir.SchemaKindUnion && len(s.UnionVariants) != 2 || name == "Untyped" && len(s.Fields) != 1 {
			t.Errorf("%s is %+v", name, s)
		}
	}
}
