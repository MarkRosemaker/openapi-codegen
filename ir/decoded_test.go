package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestFromDocument_DecodedOnly(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {
    "/answers": {"get": {
      "operationId": "getAnswer",
      "parameters": [{"name": "filter", "in": "query", "schema": {"$ref": "#/components/schemas/Filter"}}],
      "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Answer"}}}}}
    }},
    "/questions": {"post": {
      "operationId": "ask",
      "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Question"}}}},
      "responses": {"204": {"description": "sent"}}
    }}
  },
  "components": {"schemas": {
    "Answer": {"type": "object", "properties": {
      "correct": {"type": "boolean"},
      "score": {"type": "integer"},
      "meta": {"$ref": "#/components/schemas/Meta"},
      "shared": {"$ref": "#/components/schemas/Shared"},
      "next": {"$ref": "#/components/schemas/Answer"},
      "mixed": {"anyOf": [{"$ref": "#/components/schemas/Mixed"}, {"type": "null"}]}
    }},
    "Mixed": {"allOf": [
      {"type": "object", "properties": {"a": {"type": "string"}}},
      {"oneOf": [
        {"type": "object", "properties": {"x": {"type": "string"}}, "required": ["x"]},
        {"type": "object", "properties": {"y": {"type": "string"}}, "required": ["y"]}
      ]}
    ]},
    "Meta": {"type": "object", "properties": {"draft": {"type": "boolean"}}},
    "Question": {"type": "object", "properties": {"shared": {"$ref": "#/components/schemas/Shared"}}},
    "Shared": {"type": "object", "properties": {"public": {"type": "boolean"}}},
    "Filter": {"type": "object", "properties": {"open": {"type": "boolean"}}}
  }}
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "t", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	types := map[string]string{}
	for _, s := range irDoc.Schemas {
		for _, f := range s.Fields {
			types[s.Name+"."+f.JSONName] = f.Type
		}
	}

	for field, want := range map[string]string{
		// only ever decoded: no pointer to tell its zero value from leaving it out
		"Answer.correct": "bool",
		"Answer.score":   "int",
		"Answer.meta":    "Meta",
		"Meta.draft":     "bool",
		"Answer.shared":  "Shared",
		// a pointer for another reason stays: a struct cannot hold itself
		"Answer.next": "*Answer",
		// and so does one that decodes itself, which only a pointer lets read null
		"Answer.mixed": "*Mixed",
		// a request body or a parameter sends them, however deep
		"Shared.public": "*bool",
		"Filter.open":   "*bool",
	} {
		if got := types[field]; got != want {
			t.Errorf("%s: got %q, want %q", field, got, want)
		}
	}
}
