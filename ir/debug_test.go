package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestFromDocument_DebugLeavesNothingOpen(t *testing.T) {
	t.Parallel()

	const spec = `{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {"/pages": {"put": {
    "operationId": "putPage",
    "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Page"}}}},
    "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Page"}}}}}
  }}},
  "components": {"schemas": {
    "Page": {
      "type": "object",
      "required": ["meta"],
      "properties": {
        "meta": {},
        "rows": {"type": "array"},
        "extra": {"type": "object", "additionalProperties": true},
        "labels": {"type": "object", "additionalProperties": {}},
        "counts": {"type": "object", "additionalProperties": {"type": "integer"}},
        "last": {"anyOf": [{"type": "object", "additionalProperties": true}, {"type": "null"}]},
        "parent": {"not": {}}
      }
    }
  }}
}`

	for debug, want := range map[bool]map[string]string{
		false: {
			"meta":   "any",
			"rows":   "[]any",
			"extra":  "map[string]any",
			"labels": "map[string]any",
			"counts": "map[string]int",
			"last":   "map[string]any",
			"parent": "any",
		},
		// what the specification leaves open fails to decode once it holds anything
		true: {
			"meta":   "struct{}",
			"rows":   "[]struct{}",
			"extra":  "*struct{}",
			"labels": "*struct{}",
			"counts": "map[string]int",
			"last":   "*struct{}",
			"parent": "*struct{}",
		},
	} {
		doc, err := openapi.LoadFromDataJSON([]byte(spec))
		if err != nil {
			t.Fatal(err)
		}

		irDoc, err := ir.FromDocument(doc, "t", "", false, debug)
		if err != nil {
			t.Fatal(err)
		}

		if irDoc.Debug != debug {
			t.Errorf("debug %v: Document.Debug = %v", debug, irDoc.Debug)
		}

		for _, f := range schemaNamed(t, irDoc, "Page").Fields {
			if f.Type != want[f.JSONName] {
				t.Errorf("debug %v: %s is %s, want %s", debug, f.JSONName, f.Type, want[f.JSONName])
			}
		}
	}
}

// A free-form object only a request body holds can be sent in debug mode too; one a response holds as well is read as
// any other a response holds, so that what comes in it is recorded.
func TestFromDocument_DebugLeavesRequestsOpen(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {"/dispatches": {"post": {
    "operationId": "dispatch",
    "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Event"}}}},
    "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Answer"}}}}}
  }}},
  "components": {"schemas": {
    "Event": {"type": "object", "properties": {
      "client_payload": {"type": "object", "additionalProperties": true},
      "labels": {"type": "object", "additionalProperties": {}},
      "shared": {"$ref": "#/components/schemas/Shared"}
    }},
    "Answer": {"type": "object", "properties": {
      "extra": {"type": "object", "additionalProperties": true},
      "shared": {"$ref": "#/components/schemas/Shared"}
    }},
    "Shared": {"type": "object", "properties": {"extra": {"type": "object", "additionalProperties": true}}}
  }}
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "t", "", false, true)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range [][3]string{
		{"Event", "client_payload", "map[string]any"},
		{"Event", "labels", "map[string]any"},
		{"Answer", "extra", "struct{}"},
		{"Shared", "extra", "*struct{}"},
	} {
		for _, f := range schemaNamed(t, irDoc, want[0]).Fields {
			if f.JSONName == want[1] && f.Type != want[2] {
				t.Errorf("%s.%s is %s, want %s", want[0], want[1], f.Type, want[2])
			}
		}
	}
}
