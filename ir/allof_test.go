package ir_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

// loadSchemas builds the IR of a document of the component schemas given, each that no other refers to the body of a
// request of its own, so that every field is as a type a request sends has it, see TestFromDocument_DecodedOnly for
// one none does. One another refers to is sent through it and adds no reference, which would keep an allOf part from
// being folded into the only schema that refers to it.
func loadSchemas(t *testing.T, components string) *ir.Document {
	t.Helper()

	var schemas map[string]jsontext.Value
	if err := json.Unmarshal([]byte(components), &schemas); err != nil {
		t.Fatal(err)
	}

	referred := func(name string) bool {
		for other, s := range schemas {
			if other != name && strings.Contains(string(s), `"#/components/schemas/`+name+`"`) {
				return true
			}
		}

		return false
	}

	paths := map[string]any{}
	for name := range schemas {
		if referred(name) {
			continue
		}

		paths["/"+name] = map[string]any{"post": map[string]any{
			"operationId": "send" + name,
			"requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/" + name},
			}}},
			"responses": map[string]any{"204": map[string]any{"description": "sent"}},
		}}
	}

	pathsJSON, err := json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": ` + string(pathsJSON) + `,
  "components": {"schemas": ` + components + `}
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "t", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	return irDoc
}

func schemaNamed(t *testing.T, doc *ir.Document, name string) *ir.Schema {
	t.Helper()

	i := slices.IndexFunc(doc.Schemas, func(s ir.Schema) bool { return s.Name == name })
	if i < 0 {
		return nil
	}

	return &doc.Schemas[i]
}

func TestFromDocument_UnionDiscriminator(t *testing.T) {
	t.Parallel()

	doc := loadSchemas(t, `{
		"ByConst": {"oneOf": [{"$ref": "#/components/schemas/Cat"}, {"$ref": "#/components/schemas/Dog"}]},
		"ByMapping": {
			"oneOf": [{"$ref": "#/components/schemas/Cat"}, {"$ref": "#/components/schemas/Dog"}],
			"discriminator": {"propertyName": "kind", "mapping": {"meow": "Cat"}}
		},
		"Undecided": {"oneOf": [{"$ref": "#/components/schemas/Cat"}, {"$ref": "#/components/schemas/Kitten"}]},
		"Cat": {"type": "object", "properties": {"type": {"type": "string", "const": "cat"}, "kind": {"type": "string"}}},
		"Dog": {"type": "object", "properties": {"type": {"type": "string", "const": "dog"}, "kind": {"type": "string"}, "bark": {"type": "string"}}},
		"Kitten": {"type": "object", "properties": {"type": {"type": "string", "const": "cat"}}}
	}`)

	for name, want := range map[string]struct {
		discriminator string
		values        []string
	}{
		"ByConst":   {"type", []string{"cat", "dog"}},
		"ByMapping": {"kind", []string{"meow", "Dog"}},
		"Undecided": {"", []string{"", ""}},
	} {
		s := schemaNamed(t, doc, name)

		var values []string
		for _, v := range s.UnionVariants {
			values = append(values, v.Value)
		}

		if s.Discriminator != want.discriminator || !slices.Equal(values, want.values) {
			t.Errorf("%s: got %q by %v, want %q by %v", name, s.Discriminator, values, want.discriminator, want.values)
		}
	}
}

func TestFromDocument_AllOfParts(t *testing.T) {
	t.Parallel()

	doc := loadSchemas(t, `{
		"Pet": {"allOf": [
			{"$ref": "#/components/schemas/PetAllOf0"},
			{"$ref": "#/components/schemas/Named"},
			{"$ref": "#/components/schemas/PetAllOf2"}
		]},
		"Toy": {"allOf": [{"$ref": "#/components/schemas/Named"}]},
		"PetAllOf0": {"type": "object", "properties": {"id": {"type": "string"}}, "required": ["id"]},
		"Named": {"type": "object", "properties": {"name": {"type": "string"}}},
		"PetAllOf2": {"oneOf": [{"$ref": "#/components/schemas/Cat"}, {"$ref": "#/components/schemas/Dog"}]},
		"Cat": {"type": "object", "properties": {"type": {"type": "string", "const": "cat"}, "meow": {"type": "boolean"}}},
		"Dog": {"type": "object", "properties": {"type": {"type": "string", "const": "dog"}}},
		"Twice": {"allOf": [{"$ref": "#/components/schemas/PetAllOf2"}, {"$ref": "#/components/schemas/PetAllOf2"}]},
		"Either": {"oneOf": [{"$ref": "#/components/schemas/Toy"}, {"$ref": "#/components/schemas/Mixed"}]},
		"Mixed": {"allOf": [{"$ref": "#/components/schemas/Named"}, {"$ref": "#/components/schemas/Loose"}]},
		"Loose": {"oneOf": [{"type": "string"}, {"type": "integer"}]}
	}`)

	// a part only Pet uses is folded into its fields and needs no type; a shared one stays embedded
	if schemaNamed(t, doc, "PetAllOf0") != nil {
		t.Error("PetAllOf0 is still a type of its own")
	}

	pet := schemaNamed(t, doc, "Pet")

	var fields []string
	for _, f := range pet.Fields {
		fields = append(fields, f.Name+"|"+f.Type+"|"+f.JSONTag)
	}

	want := []string{`ID|string|json:"id"`, "|Named|", `PetAllOf2|PetAllOf2|json:"-"`}
	if !slices.Equal(fields, want) {
		t.Errorf("Pet fields: got %q, want %q", fields, want)
	}

	if !pet.Fields[1].Embedded || !slices.Equal(pet.Members, []string{"id", "name"}) {
		t.Errorf("Pet: got embedded %t and members %v, want Named embedded and members id, name", pet.Fields[1].Embedded, pet.Members)
	}

	// the union is a field of its own, its alternatives told apart by type
	u := pet.AllOfUnion
	if u == nil || u.FieldName != "PetAllOf2" || u.Discriminator != "type" || len(u.Variants) != 2 ||
		!slices.Equal(u.Variants[0].Members, []string{"meow", "type"}) {
		t.Errorf("Pet: got union %+v, want PetAllOf2 by type with Cat's members", u)
	}

	if got := schemaNamed(t, doc, "Twice").Unimplemented; got == "" {
		t.Error("Twice: an allOf of two unions is not marked unimplemented")
	}

	// an alternative that extends a union of scalars is no object, so its members cannot tell it apart
	if v := schemaNamed(t, doc, "Either").UnionVariants; len(v) != 2 || !v[0].Object || v[1].Object {
		t.Errorf("Either: got variants %+v, want Toy an object and Mixed none", v)
	}
}

func TestUnionVariant_Assign(t *testing.T) {
	t.Parallel()

	for want, c := range map[string]ir.UnionVariant{
		"v.Cat = &vv": {FieldName: "Cat"},
		"v.U.Pet = &Pet{Cat: &vv}": {
			FieldName: "Cat", Path: []ir.UnionStep{{Field: "Pet", Type: "Pet"}},
		},
		"v.U.Value = &Value{Simple: &Simple{Number: &vv}}": {
			FieldName: "Number", Path: []ir.UnionStep{{Field: "Value", Type: "Value"}, {Field: "Simple", Type: "Simple"}},
		},
	} {
		v := "v"
		if len(c.Path) > 0 {
			v = "v.U"
		}

		if got := c.Assign(v); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestFromDocument_SuccessReturns(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {
    "/map": {"get": {"operationId": "getMap", "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"type": "object", "additionalProperties": true}}}}}}},
    "/named": {"get": {"operationId": "getNamed", "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Tickers"}}}}}}},
    "/empty": {"delete": {"operationId": "deleteThing", "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"type": "object"}}}}}}},
    "/emptyRef": {"delete": {"operationId": "deleteOther", "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/emptyObject"}}}}}}}
  },
  "components": {"schemas": {
    "Tickers": {"type": "object", "additionalProperties": {"type": "string"}},
    "emptyObject": {"type": "object"}
  }}
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "t", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	for _, op := range irDoc.Operations {
		got := "error only"
		if op.SuccessReturn != nil {
			got = op.SuccessReturn.Nilable()
		}

		// a map is returned as it is, nilable on its own; an empty object only decides whether the call failed
		want := map[string]string{
			"GetMap":      "map[string]any",
			"GetNamed":    "Tickers",
			"DeleteThing": "error only",
			"DeleteOther": "error only",
		}[op.Name]

		if got != want {
			t.Errorf("%s returns %s, want %s", op.Name, got, want)
		}

		// the server still writes the empty object the specification promises
		if empty := want == "error only"; op.EmptySuccess != empty {
			t.Errorf("%s: EmptySuccess is %t, want %t", op.Name, op.EmptySuccess, empty)
		}
	}
}

func TestFromDocument_AllOfBesideProperties(t *testing.T) {
	t.Parallel()

	// properties of a schema's own beside its allOf join the parts', with or without "type": "object"
	doc := loadSchemas(t, `{
		"Typed": {"type": "object", "required": ["code"], "properties": {"code": {"type": "string"}},
			"allOf": [{"$ref": "#/components/schemas/Common"}, {"type": "object", "properties": {"detail": {"type": "string"}}}]},
		"Untyped": {"required": ["code"], "properties": {"code": {"type": "string"}}, "allOf": [{"$ref": "#/components/schemas/Common"}]},
		"Common": {"type": "object", "required": ["object", "status"], "properties": {"object": {"type": "string"}, "status": {"type": "integer"}}}
	}`)

	for name, want := range map[string][]string{
		"Typed":   {"Common", "Detail string", "Code string"},
		"Untyped": {"Common", "Code string"},
	} {
		s := schemaNamed(t, doc, name)
		if s == nil {
			t.Fatalf("%s has no type", name)
		}

		var got []string
		for _, f := range s.Fields {
			if f.Embedded {
				got = append(got, f.Type)
			} else {
				got = append(got, f.Name+" "+f.Type)
			}
		}

		if !slices.Equal(got, want) {
			t.Errorf("%s fields: got %q, want %q", name, got, want)
		}

		if !slices.Contains(s.Members, "code") || !slices.Contains(s.Members, "object") {
			t.Errorf("%s members: got %q", name, s.Members)
		}
	}
}
