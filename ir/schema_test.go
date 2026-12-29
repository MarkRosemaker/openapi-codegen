package ir_test

import (
	"encoding/json/jsontext"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestGoTypeZeroValue(t *testing.T) {
	tests := []struct {
		t    ir.GoType
		want string
	}{
		{ir.GoType{Name: "Pet", IsPointer: true}, "nil"},
		{ir.GoType{Name: "Pet", IsSlice: true}, "nil"},
		{ir.GoType{Name: "string"}, `""`},
		{ir.GoType{Name: "bool"}, "false"},
		{ir.GoType{Name: "int"}, "0"},
		{ir.GoType{Name: "int32"}, "0"},
		{ir.GoType{Name: "int64"}, "0"},
		{ir.GoType{Name: "uint"}, "0"},
		{ir.GoType{Name: "float32"}, "0"},
		{ir.GoType{Name: "float64"}, "0"},
		{ir.GoType{Name: "Pet"}, "Pet{}"},
		{ir.GoType{Name: "uuid.UUID"}, "uuid.Nil()"},
	}
	for _, tc := range tests {
		if got := tc.t.ZeroValue(); got != tc.want {
			t.Errorf("GoType{%q, ptr=%v, slice=%v}.ZeroValue() = %q, want %q",
				tc.t.Name, tc.t.IsPointer, tc.t.IsSlice, got, tc.want)
		}
	}
}

func TestSchemaGoType(t *testing.T) {
	tests := []struct {
		name    string
		schema  openapi.Schema
		want    string
		wantErr bool
	}{
		// boolean
		{name: "bool", schema: openapi.Schema{Type: openapi.TypeBoolean}, want: "bool"},
		// integer
		{name: "int", schema: openapi.Schema{Type: openapi.TypeInteger}, want: "int"},
		{name: "int32", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatInt32}, want: "int32"},
		{name: "int64", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatInt64}, want: "int64"},
		{name: "uint", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatUint}, want: "uint"},
		{name: "uint32", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatUint32}, want: "uint32"},
		{name: "uint64", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatUint64}, want: "uint64"},
		{name: "duration", schema: openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDuration}, want: "time.Duration"},
		// number
		{name: "float64", schema: openapi.Schema{Type: openapi.TypeNumber}, want: "float64"},
		{name: "float64-double", schema: openapi.Schema{Type: openapi.TypeNumber, Format: openapi.FormatDouble}, want: "float64"},
		{name: "float32", schema: openapi.Schema{Type: openapi.TypeNumber, Format: openapi.FormatFloat}, want: "float32"},
		// string
		{name: "string", schema: openapi.Schema{Type: openapi.TypeString}, want: "string"},
		{name: "string-password", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatPassword}, want: "string"},
		{name: "string-byte", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatByte}, want: "string"},
		{name: "string-binary", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatBinary}, want: "string"},
		{name: "string-zipcode", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatZipCode}, want: "string"},
		{name: "uuid", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatUUID}, want: "uuid.UUID"},
		{name: "uri", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURI}, want: "url.URL"},
		{name: "uriref", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURIRef}, want: "url.URL"},
		{name: "email", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatEmail}, want: "types.Email"},
		{name: "datetime", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateTime}, want: "time.Time"},
		{name: "date", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDate}, want: "civil.Date"},
		{name: "ipv4", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatIPv4}, want: "net.IP"},
		{name: "ipv6", schema: openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatIPv6}, want: "net.IP"},
		// a format the generator does not know gives the plain type
		{name: "unknown-integer-format", schema: openapi.Schema{Type: openapi.TypeInteger, Format: "base36"}, want: "int"},
		{name: "unknown-number-format", schema: openapi.Schema{Type: openapi.TypeNumber, Format: "complex128"}, want: "float64"},
		{name: "unknown-string-format", schema: openapi.Schema{Type: openapi.TypeString, Format: "json"}, want: "string"},
		// errors
		{name: "unknown-type", schema: openapi.Schema{Type: "unknown"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ir.SchemaGoType(&tc.schema)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("SchemaGoType() expected error, got %q", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("SchemaGoType() unexpected error: %v", err)
			}

			if got.String() != tc.want {
				t.Errorf("SchemaGoType() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSchemaGoType_Array(t *testing.T) {
	items := &openapi.Schema{Type: openapi.TypeString}

	s := &openapi.Schema{Type: openapi.TypeArray, Items: items}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "[]string" {
		t.Errorf("got %q, want []string", got)
	}
}

func TestSchemaGoType_ArrayRef(t *testing.T) {
	items := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/MyObject", Value: &openapi.Schema{Type: openapi.TypeObject}}}

	s := &openapi.Schema{Type: openapi.TypeArray, Items: items}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "[]MyObject" {
		t.Errorf("got %q, want []MyObject", got)
	}
}

// TestSchemaRefGoType_NamedArrayViaRef covers a $ref to a named component
// schema that is itself array-kind (e.g. "type TimeEntries []TimeEntry"):
// the resolved GoType is already a nilable Go type on its own, so Nilable
// must not add a pointer to it.
func TestSchemaGoType_RefNamedArrayViaRef(t *testing.T) {
	ref := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/TimeEntries", Value: &openapi.Schema{Type: openapi.TypeArray, Items: &openapi.Schema{Type: openapi.TypeString}}}}

	got, err := ir.SchemaGoType(ref)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "TimeEntries" {
		t.Errorf("String() = %q, want TimeEntries", got.String())
	}

	if got.Nilable() != "TimeEntries" {
		t.Errorf("Nilable() = %q, want TimeEntries", got.Nilable())
	}
}

func TestSchemaGoType_MapAdditional(t *testing.T) {
	addl := &openapi.Schema{Type: openapi.TypeString}

	s := &openapi.Schema{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Schema: addl}}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "map[string]string" {
		t.Errorf("got %q, want map[string]string", got)
	}

	s.AdditionalProperties.Schema = &openapi.Schema{Type: openapi.TypeArray, Items: addl}

	if got, err = ir.SchemaGoType(s); err != nil {
		t.Fatal(err)
	} else if got.String() != "map[string][]string" {
		t.Errorf("got %q for a map of lists, want map[string][]string", got)
	}
}

// TestSchemaGoType_EnumFormat: an enum of a format whose Go type has no constants is one of strings.
func TestSchemaGoType_EnumFormat(t *testing.T) {
	s := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURI, Enum: []jsontext.Value{jsontext.Value(`"https://schema.org/InStock"`)}}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "string" {
		t.Errorf("got %q, want string", got)
	}
}

// TestFromComponentSchemas_NameNoTagHolds: a member whose name Go's json tags cannot hold fails generation, where the
// client would otherwise read another member or none.
func TestFromComponentSchemas_NameNoTagHolds(t *testing.T) {
	for _, name := range []string{"a,b", `a"b`, "a`b", "a'b", `a\b`, "", "-"} {
		s := &openapi.Schema{Type: openapi.TypeObject, Required: []string{name}}
		s.Properties.Set(name, &openapi.Schema{Type: openapi.TypeString})

		schemas := openapi.Schemas{}
		schemas.Set("Odd", s)

		if _, err := ir.FromComponentSchemas(schemas); err == nil {
			t.Errorf("a member named %q did not fail", name)
		}
	}
}

func TestFromComponentSchemas_Struct(t *testing.T) {
	props := openapi.Schemas{}
	idRef := &openapi.Schema{Type: openapi.TypeInteger}
	props.Set("id", idRef)

	nameRef := &openapi.Schema{Type: openapi.TypeString}
	props.Set("name", nameRef)

	schemas := openapi.Schemas{}
	schemas.Set("Pet", &openapi.Schema{
		Type:        openapi.TypeObject,
		Properties:  props,
		Required:    []string{"id"},
		Description: "A pet",
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Name != "Pet" {
		t.Errorf("Name = %q, want Pet", s.Name)
	}

	if s.Kind != ir.SchemaKindStruct {
		t.Errorf("Kind = %v, want SchemaKindStruct", s.Kind)
	}

	if s.Description != "A pet" {
		t.Errorf("Description = %q, want 'A pet'", s.Description)
	}

	if len(s.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(s.Fields))
	}

	// id field (required) — strcase.ToGoPascal expands "id" to the initialism "ID"
	id := s.Fields[0]
	if id.Name != "ID" {
		t.Errorf("Fields[0].Name = %q, want ID", id.Name)
	}

	if id.JSONName != "id" {
		t.Errorf("Fields[0].JSONName = %q, want id", id.JSONName)
	}

	if id.Type != "int" {
		t.Errorf("Fields[0].Type = %q, want int", id.Type)
	}

	if !id.Required {
		t.Error("Fields[0].Required = false, want true")
	}

	if id.JSONTag != `json:"id"` {
		t.Errorf("Fields[0].JSONTag = %q, want json:\"id\"", id.JSONTag)
	}

	// name field (optional string)
	name := s.Fields[1]
	if name.Name != "Name" {
		t.Errorf("Fields[1].Name = %q, want Name", name.Name)
	}

	if name.JSONTag != `json:"name,omitzero"` {
		t.Errorf("Fields[1].JSONTag = %q, want json:\"name\"", name.JSONTag)
	}
}

func TestFromDocument_FieldTypesAndTags(t *testing.T) {
	t.Parallel()

	doc := loadSchemas(t, `{
		"Filter": {
			"type": "object",
			"required": ["count", "on", "id", "when", "tags", "nullCount", "nullName"],
			"properties": {
				"count": {"type": "integer"},
				"on": {"type": "boolean"},
				"id": {"type": "string"},
				"when": {"type": "string", "format": "date-time"},
				"tags": {"type": "array", "items": {"type": "string"}},
				"nullCount": {"oneOf": [{"type": "integer"}, {"type": "null"}]},
				"nullName": {"oneOf": [{"type": "string"}, {"type": "null"}]},
				"seed": {"anyOf": [{"type": "integer"}, {"type": "null"}], "default": 0},
				"nullLimit": {"anyOf": [{"type": "integer"}, {"type": "null"}]},
				"nullArchived": {"anyOf": [{"type": "boolean"}, {"type": "null"}], "default": false},
				"limit": {"type": "integer"},
				"pageSize": {"type": "integer", "minimum": 1},
				"offset": {"type": "integer", "default": 0},
				"archived": {"type": "boolean"},
				"name": {"type": "string"},
				"site": {"type": "string", "format": "uri"},
				"before": {"type": "string", "format": "date-time"},
				"ids": {"type": "array", "items": {"type": "string"}},
				"labels": {"type": "object", "additionalProperties": {"type": "string"}},
				"ratio": {"type": "number"},
				"extra": {},
				"empty": {"type": "object"},
				"owner": {"$ref": "#/components/schemas/Owner"},
				"options": {"$ref": "#/components/schemas/Options"},
				"next": {"$ref": "#/components/schemas/Filter"}
			}
		},
		"Owner": {"type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}},
		"Options": {"type": "object", "properties": {"verbose": {"type": "boolean"}}}
	}`)

	got := map[string]string{}
	for _, f := range schemaNamed(t, doc, "Filter").Fields {
		got[f.JSONName] = f.Type + " " + f.JSONTag
	}

	// An optional field is omitted when unset, and a required one is always sent. A pointer is there only where its
	// zero value is a value of its own, or to keep a struct from containing itself. Null reads as the zero value, so
	// that a field may be null makes it no pointer.
	for name, want := range map[string]string{
		"count":        `int json:"count"`,
		"on":           `bool json:"on"`,
		"id":           `string json:"id"`,
		"when":         `time.Time json:"when"`,
		"tags":         `[]string json:"tags"`,
		"nullCount":    `*int json:"nullCount"`,
		"seed":         `int json:"seed,omitzero"`,
		"nullLimit":    `*int json:"nullLimit,omitzero"`,
		"nullArchived": `bool json:"nullArchived,omitzero"`,
		"nullName":     `string json:"nullName"`,
		"limit":        `*int json:"limit,omitzero"`,
		"pageSize":     `int json:"pageSize,omitzero"`,
		"offset":       `int json:"offset,omitzero"`,
		"archived":     `*bool json:"archived,omitzero"`,
		"name":         `string json:"name,omitzero"`,
		"site":         `url.URL json:"site,omitzero"`,
		"before":       `time.Time json:"before,omitzero"`,
		"ids":          `[]string json:"ids,omitzero"`,
		"labels":       `map[string]string json:"labels,omitzero"`,
		"ratio":        `*float64 json:"ratio,omitzero"`,
		"extra":        `any json:"extra,omitzero"`,
		"empty":        `*struct{} json:"empty,omitzero"`,
		"owner":        `Owner json:"owner,omitzero"`,
		"options":      `*Options json:"options,omitzero"`,
		"next":         `*Filter json:"next,omitzero"`,
	} {
		if got[name] != want {
			t.Errorf("%s: got %s, want %s", name, got[name], want)
		}
	}
}

func TestFromDocument_NullableRefDescription(t *testing.T) {
	doc := loadSchemas(t, `{
		"Pet": {
			"type": "object",
			"properties": {
				"owner": {"anyOf": [{"$ref": "#/components/schemas/Owner"}, {"type": "null"}]},
				"sitter": {"description": "Who looks after it", "anyOf": [{"$ref": "#/components/schemas/Owner"}, {"type": "null"}]},
				"vet": {"anyOf": [{"description": "Who treats it", "$ref": "#/components/schemas/Owner"}, {"type": "null"}]}
			}
		},
		"Owner": {"description": "A person", "type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}}
	}`)

	got := map[string]string{}
	for _, f := range schemaNamed(t, doc, "Pet").Fields {
		got[f.JSONName] = f.Description
	}

	// a field of X or null says what X is, unless it or the reference to X says something of its own
	if got["owner"] != "A person" || got["sitter"] != "Who looks after it" || got["vet"] != "Who treats it" {
		t.Errorf("got %q", got)
	}
}

func TestFromDocument_UnionFieldTypes(t *testing.T) {
	t.Parallel()

	doc := loadSchemas(t, `{
		"Value": {"oneOf": [
			{"type": "string"},
			{"type": "array", "items": {"type": "string"}},
			{"type": "object", "additionalProperties": {"type": "integer"}},
			{"type": "integer"},
			{"type": "string", "format": "date-time"},
			{"$ref": "#/components/schemas/Owner"}
		]},
		"Owner": {"type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}}
	}`)

	var got []string
	for _, v := range schemaNamed(t, doc, "Value").UnionVariants {
		got = append(got, v.FieldType()+" "+v.IsSet("x"))
	}

	// a pointer only where the zero value could be the alternative's own
	want := []string{
		`string x != ""`,
		`[]string x != nil`,
		`map[string]int x != nil`,
		`*int x != nil`,
		`*time.Time x != nil`,
		`*Owner x != nil`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// An alternative that is a list is named as openapi-flatten names one: the plural of its items' name, or that name and
// List where the items are a list or a map or the name takes no s. OpenAI's prompt is a string, strings, tokens or
// lists of tokens.
func TestFromDocument_UnionFieldNames(t *testing.T) {
	t.Parallel()

	doc := loadSchemas(t, `{
		"Prompt": {"oneOf": [
			{"type": "string"},
			{"type": "array", "items": {"type": "string"}},
			{"type": "array", "items": {"type": "integer"}},
			{"type": "array", "items": {"type": "array", "items": {"type": "integer"}}},
			{"type": "array", "items": {"type": "array", "items": {"type": "array", "items": {"type": "number"}}}},
			{"type": "array", "items": {"type": "array", "items": {"$ref": "#/components/schemas/Owner"}}},
			{"type": "array", "items": {"type": "object", "additionalProperties": {"type": "integer"}}},
			{"type": "array", "items": {}},
			{"type": "object", "additionalProperties": {"type": "object", "additionalProperties": {"type": "integer"}}}
		]},
		"Shelf": {"oneOf": [
			{"type": "array", "items": {"$ref": "#/components/schemas/Entry"}},
			{"type": "array", "items": {"$ref": "#/components/schemas/Media"}},
			{"type": "array", "items": {"$ref": "#/components/schemas/Tags"}}
		]},
		"Owner": {"type": "object", "required": ["id"], "properties": {"id": {"type": "string"}}},
		"Entry": {"type": "object", "required": ["line"], "properties": {"line": {"type": "integer"}}},
		"Media": {"type": "object", "required": ["url"], "properties": {"url": {"type": "string"}}},
		"Tags": {"type": "array", "items": {"type": "string"}}
	}`)

	for union, want := range map[string][]string{
		"Prompt": {
			"String: string",
			"Strings: []string",
			"Ints: []int",
			"IntsList: [][]int",
			"Float64sListList: [][][]float64",
			"OwnersList: []Owners",
			"MapOfIntList: []map[string]int",
			"AnyList: []any",
			"MapOfMapOfInt: map[string]map[string]int",
		},
		// an inline list of a reference is a list type of its own, named so
		"Shelf": {"Entries: Entries", "MediaList: MediaList", "TagsList: TagsList"},
	} {
		var got []string
		for _, v := range schemaNamed(t, doc, union).UnionVariants {
			got = append(got, v.FieldName+": "+v.FieldType())
		}

		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", union, got, want)
		}
	}
}

func TestFromComponentSchemas_Enum(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("Status", &openapi.Schema{
		Type: openapi.TypeString,
		Enum: []jsontext.Value{jsontext.Value(`"active"`), jsontext.Value(`"inactive"`), jsontext.Value(`"4xx"`)},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Kind != ir.SchemaKindEnum {
		t.Errorf("Kind = %v, want SchemaKindEnum", s.Kind)
	}

	if s.Type != "string" {
		t.Errorf("EnumType = %q, want string", s.Type)
	}

	if len(s.EnumValues) != 3 {
		t.Fatalf("expected 3 enum values, got %d", len(s.EnumValues))
	}

	if s.EnumValues[0].GoName != "StatusActive" {
		t.Errorf("EnumValues[0].GoName = %q, want StatusActive", s.EnumValues[0].GoName)
	}

	if s.EnumValues[0].Value != "active" {
		t.Errorf("EnumValues[0].Value = %q, want active", s.EnumValues[0].Value)
	}

	if s.EnumValues[0].Literal != `"active"` {
		t.Errorf("EnumValues[0].Literal = %q, want %q", s.EnumValues[0].Literal, `"active"`)
	}
	// "4xx" starts with digit → "FourXx"
	if s.EnumValues[2].GoName != "StatusFourXx" {
		t.Errorf("EnumValues[2].GoName = %q, want StatusFourXx", s.EnumValues[2].GoName)
	}
}

// TestFromComponentSchemas_EnumVarNames covers x-enum-varnames, matching
// oapi-codegen's own extension:
// https://github.com/oapi-codegen/oapi-codegen/blob/main/docs/extensions.md#x-enum-varnames--x-enumnames
func TestFromComponentSchemas_EnumVarNames(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("ClientType", &openapi.Schema{
		Type:       openapi.TypeString,
		Enum:       []jsontext.Value{jsontext.Value(`"ACT"`), jsontext.Value(`"EXP"`)},
		Extensions: jsontext.Value(`{"x-enum-varnames":["Active","Expired"]}`),
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].EnumValues) != 2 {
		t.Fatalf("unexpected schemas/enum values: %+v", got)
	}

	ev := got[0].EnumValues
	if ev[0].GoName != "ClientTypeActive" {
		t.Errorf("EnumValues[0].GoName = %q, want ClientTypeActive", ev[0].GoName)
	}

	if ev[0].Value != "ACT" || ev[0].Literal != `"ACT"` {
		t.Errorf("EnumValues[0] Value/Literal = %q/%q, want ACT/%q (unaffected by the rename)", ev[0].Value, ev[0].Literal, `"ACT"`)
	}

	if ev[1].GoName != "ClientTypeExpired" {
		t.Errorf("EnumValues[1].GoName = %q, want ClientTypeExpired", ev[1].GoName)
	}
}

// TestFromComponentSchemas_EnumNames covers the x-enumNames alias, and that
// a name missing from the array (fewer entries than enum values) falls back
// to the usual value-derived name for that position.
func TestFromComponentSchemas_EnumNames(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("Status", &openapi.Schema{
		Type:       openapi.TypeString,
		Enum:       []jsontext.Value{jsontext.Value(`"active"`), jsontext.Value(`"inactive"`)},
		Extensions: jsontext.Value(`{"x-enumNames":["Enabled"]}`),
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].EnumValues) != 2 {
		t.Fatalf("unexpected schemas/enum values: %+v", got)
	}

	ev := got[0].EnumValues
	if ev[0].GoName != "StatusEnabled" {
		t.Errorf("EnumValues[0].GoName = %q, want StatusEnabled", ev[0].GoName)
	}

	if ev[1].GoName != "StatusInactive" {
		t.Errorf("EnumValues[1].GoName = %q, want StatusInactive (no override, value-derived)", ev[1].GoName)
	}
}

func TestFromComponentSchemas_EnumInteger(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("Priority", &openapi.Schema{
		Type: openapi.TypeInteger,
		Enum: []jsontext.Value{jsontext.Value(`1`), jsontext.Value(`2`), jsontext.Value(`3`)},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Kind != ir.SchemaKindEnum {
		t.Errorf("Kind = %v, want SchemaKindEnum", s.Kind)
	}

	if s.Type != "int" {
		t.Errorf("EnumType = %q, want int", s.Type)
	}

	if len(s.EnumValues) != 3 {
		t.Fatalf("expected 3 enum values, got %d", len(s.EnumValues))
	}

	if s.EnumValues[0].Value != "1" {
		t.Errorf("EnumValues[0].Value = %q, want 1", s.EnumValues[0].Value)
	}

	if s.EnumValues[0].Literal != "1" {
		t.Errorf("EnumValues[0].Literal = %q, want 1", s.EnumValues[0].Literal)
	}

	if s.EnumValues[0].GoName != "PriorityOne" {
		t.Errorf("EnumValues[0].GoName = %q, want PriorityOne", s.EnumValues[0].GoName)
	}
}

func TestFromComponentSchemas_EnumBoolean(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("Flag", &openapi.Schema{
		Type: openapi.TypeBoolean,
		Enum: []jsontext.Value{jsontext.Value(`true`), jsontext.Value(`false`)},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Type != "bool" {
		t.Errorf("EnumType = %q, want bool", s.Type)
	}

	if len(s.EnumValues) != 2 {
		t.Fatalf("expected 2 enum values, got %d", len(s.EnumValues))
	}

	if s.EnumValues[0].Literal != "true" {
		t.Errorf("EnumValues[0].Literal = %q, want true", s.EnumValues[0].Literal)
	}

	if s.EnumValues[1].Literal != "false" {
		t.Errorf("EnumValues[1].Literal = %q, want false", s.EnumValues[1].Literal)
	}
}

func TestFromComponentSchemas_ArrayAlias(t *testing.T) {
	items := &openapi.Schema{Type: openapi.TypeString}

	schemas := openapi.Schemas{}
	schemas.Set("Tags", &openapi.Schema{
		Type:  openapi.TypeArray,
		Items: items,
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Kind != ir.SchemaKindAlias {
		t.Errorf("Kind = %v, want SchemaKindAlias", s.Kind)
	}

	if s.Type != "[]string" {
		t.Errorf("Type = %q, want []string", s.Type)
	}
}

func TestFromComponentSchemas_Tuple(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("StateVector", &openapi.Schema{
		Type: openapi.TypeArray,
		PrefixItems: openapi.SchemaList{
			&openapi.Schema{Type: openapi.TypeString},
			&openapi.Schema{Type: openapi.TypeInteger},
			&openapi.Schema{Type: openapi.TypeBoolean},
		},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Kind != ir.SchemaKindTuple {
		t.Fatalf("Kind = %v, want SchemaKindTuple", s.Kind)
	}

	wantFields := []ir.Field{
		{Name: "Item0", Type: "string"},
		{Name: "Item1", Type: "int"},
		{Name: "Item2", Type: "bool"},
	}

	if len(s.Fields) != len(wantFields) {
		t.Fatalf("len(Fields) = %d, want %d", len(s.Fields), len(wantFields))
	}

	for i, want := range wantFields {
		if s.Fields[i] != want {
			t.Errorf("Fields[%d] = %+v, want %+v", i, s.Fields[i], want)
		}
	}
}

// TestFromComponentSchemas_TupleFieldDescription covers a prefixItems entry's
// own description becoming that position's field description, the same way
// an object property's does.
func TestFromComponentSchemas_TupleFieldDescription(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("StateVector", &openapi.Schema{
		Type: openapi.TypeArray,
		PrefixItems: openapi.SchemaList{
			&openapi.Schema{Type: openapi.TypeString, Description: "The ICAO 24-bit address."},
			&openapi.Schema{Type: openapi.TypeInteger},
		},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 2 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	if got, want := got[0].Fields[0].Description, "The ICAO 24-bit address."; got != want {
		t.Errorf("Fields[0].Description = %q, want %q", got, want)
	}

	if got := got[0].Fields[1].Description; got != "" {
		t.Errorf("Fields[1].Description = %q, want empty", got)
	}
}

// TestFromComponentSchemas_TupleWidePadding covers a tuple with more than 10
// positions: the zero-padding must be wide enough that every field name
// sorts the same as its position (Item00 before Item01 before ... Item10),
// not the lexical-but-wrong Item0, Item1, Item10, Item2 a fixed single digit
// would produce.
func TestFromComponentSchemas_TupleWidePadding(t *testing.T) {
	prefixItems := make(openapi.SchemaList, 11)
	for i := range prefixItems {
		prefixItems[i] = &openapi.Schema{Type: openapi.TypeString}
	}

	schemas := openapi.Schemas{}
	schemas.Set("Wide", &openapi.Schema{Type: openapi.TypeArray, PrefixItems: prefixItems})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	s := got[0]
	if got, want := s.Fields[0].Name, "Item00"; got != want {
		t.Errorf("Fields[0].Name = %q, want %q", got, want)
	}

	if got, want := s.Fields[10].Name, "Item10"; got != want {
		t.Errorf("Fields[10].Name = %q, want %q", got, want)
	}
}

// TestFromComponentSchemas_XGoNameType covers overriding a named component's
// own Go type name via x-go-name, the same as oapi-codegen's extension:
// https://github.com/oapi-codegen/oapi-codegen/blob/main/docs/extensions.md#x-go-name
func TestFromComponentSchemas_XGoNameType(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("ClientWithExtension", &openapi.Schema{
		Type:       openapi.TypeObject,
		Extensions: jsontext.Value(`{"x-go-name":"ClientRenamedByExtension"}`),
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	if got[0].Name != "ClientRenamedByExtension" {
		t.Errorf("Name = %q, want ClientRenamedByExtension", got[0].Name)
	}
}

// TestFromComponentSchemas_XGoNameField covers overriding a single property's
// Go field name via x-go-name, while its JSON tag keeps the wire name.
func TestFromComponentSchemas_XGoNameField(t *testing.T) {
	props := openapi.Schemas{}
	props.Set("id", &openapi.Schema{
		Type:       openapi.TypeNumber,
		Extensions: jsontext.Value(`{"x-go-name":"AccountIdentifier"}`),
	})

	schemas := openapi.Schemas{}
	schemas.Set("Client", &openapi.Schema{Type: openapi.TypeObject, Properties: props})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	f := got[0].Fields[0]
	if f.Name != "AccountIdentifier" {
		t.Errorf("Name = %q, want AccountIdentifier", f.Name)
	}

	if f.JSONName != "id" {
		t.Errorf("JSONName = %q, want id (the wire name, unaffected by x-go-name)", f.JSONName)
	}
}

// TestFromComponentSchemas_XGoNameRespectedThroughRef covers a property that
// references a named component carrying its own x-go-name: the override is
// respected for the field too, the same as it would be if the schema were
// inline instead of behind a $ref.
func TestFromComponentSchemas_XGoNameRespectedThroughRef(t *testing.T) {
	petSchema := &openapi.Schema{
		Type:       openapi.TypeObject,
		Extensions: jsontext.Value(`{"x-go-name":"Animal"}`),
	}

	props := openapi.Schemas{}
	props.Set("pet", &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Pet", Value: petSchema}})

	schemas := openapi.Schemas{}
	schemas.Set("Pet", petSchema)
	schemas.Set("Owner", &openapi.Schema{Type: openapi.TypeObject, Properties: props})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	var owner *ir.Schema
	for i := range got {
		if got[i].Name == "Owner" {
			owner = &got[i]
		}
	}

	if owner == nil || len(owner.Fields) != 1 {
		t.Fatalf("unexpected schemas: %+v", got)
	}

	if got, want := owner.Fields[0].Name, "Animal"; got != want {
		t.Errorf("Name = %q, want %q (Pet's own x-go-name, respected through the $ref)", got, want)
	}
}

// TestFromComponentSchemas_XGoNameTuplePosition covers x-go-name on a
// prefixItems entry, naming that tuple position instead of leaving it ItemNN.
func TestFromComponentSchemas_XGoNameTuplePosition(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("StateVector", &openapi.Schema{
		Type: openapi.TypeArray,
		PrefixItems: openapi.SchemaList{
			&openapi.Schema{Type: openapi.TypeString, Extensions: jsontext.Value(`{"x-go-name":"Icao24"}`)},
			&openapi.Schema{Type: openapi.TypeString},
		},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 2 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	if got, want := got[0].Fields[0].Name, "Icao24"; got != want {
		t.Errorf("Fields[0].Name = %q, want %q", got, want)
	}

	if got, want := got[0].Fields[1].Name, "Item1"; got != want {
		t.Errorf("Fields[1].Name = %q, want %q (no override, unaffected)", got, want)
	}
}

// TestFromComponentSchemas_XGoNameTuplePositionThroughRef covers a
// prefixItems entry that references a named component carrying its own
// x-go-name: the override is respected for that position too, not just for
// an inline entry.
func TestFromComponentSchemas_XGoNameTuplePositionThroughRef(t *testing.T) {
	icaoSchema := &openapi.Schema{
		Type:       openapi.TypeString,
		Extensions: jsontext.Value(`{"x-go-name":"Icao24"}`),
	}

	schemas := openapi.Schemas{}
	schemas.Set("Icao24Code", icaoSchema)
	schemas.Set("StateVector", &openapi.Schema{
		Type: openapi.TypeArray,
		PrefixItems: openapi.SchemaList{
			{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Icao24Code", Value: icaoSchema}},
			&openapi.Schema{Type: openapi.TypeString},
		},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	var stateVector *ir.Schema
	for i := range got {
		if got[i].Name == "StateVector" {
			stateVector = &got[i]
		}
	}

	if stateVector == nil || len(stateVector.Fields) != 2 {
		t.Fatalf("unexpected schemas: %+v", got)
	}

	if got, want := stateVector.Fields[0].Name, "Icao24"; got != want {
		t.Errorf("Fields[0].Name = %q, want %q (Icao24Code's own x-go-name, respected through the $ref)", got, want)
	}
}

func TestFromComponentSchemas_Scalars(t *testing.T) {
	// A named scalar component is declared like any other: a $ref resolves to
	// its name, and a response body decoded into it can carry an Error method,
	// which a bare string or int cannot.
	schemas := openapi.Schemas{}
	schemas.Set("Count", &openapi.Schema{Type: openapi.TypeInteger})
	schemas.Set("Name", &openapi.Schema{Type: openapi.TypeString})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 schemas, got %d", len(got))
	}

	for i, want := range []struct{ name, goType string }{
		{"Count", "int"},
		{"Name", "string"},
	} {
		if got[i].Name != want.name {
			t.Errorf("[%d].Name = %q, want %q", i, got[i].Name, want.name)
		}

		if got[i].Kind != ir.SchemaKindAlias {
			t.Errorf("[%d].Kind = %v, want %v", i, got[i].Kind, ir.SchemaKindAlias)
		}

		if got[i].Type != want.goType {
			t.Errorf("[%d].Type = %q, want %q", i, got[i].Type, want.goType)
		}
	}
}

func TestFromComponentSchemas_AllOf(t *testing.T) {
	// Base schema: type object with one property
	baseRef := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Base"}}

	nameRef := &openapi.Schema{Type: openapi.TypeString}
	inlineProps := openapi.Schemas{}
	inlineProps.Set("name", nameRef)

	inlineEntry := &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: inlineProps,
		Required:   []string{"name"},
	}

	schemas := openapi.Schemas{}
	schemas.Set("Child", &openapi.Schema{
		AllOf: openapi.SchemaList{baseRef, inlineEntry},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Kind != ir.SchemaKindAllOf {
		t.Errorf("Kind = %v, want SchemaKindAllOf", s.Kind)
	}

	if len(s.Fields) != 2 {
		t.Fatalf("expected 2 fields (1 embedded + 1 regular), got %d", len(s.Fields))
	}

	embed := s.Fields[0]
	if !embed.Embedded {
		t.Error("first field: Embedded = false, want true")
	}

	if embed.Type != "Base" {
		t.Errorf("first field Type = %q, want %q", embed.Type, "Base")
	}

	regular := s.Fields[1]
	if regular.Embedded {
		t.Error("second field: Embedded = true, want false")
	}

	if regular.Name != "Name" {
		t.Errorf("second field Name = %q, want %q", regular.Name, "Name")
	}

	if regular.Type != "string" {
		t.Errorf("second field Type = %q, want %q", regular.Type, "string")
	}
}

func TestFromComponentSchemas_MapObject(t *testing.T) {
	// A named map component is declared whatever its value type. A property
	// referencing it resolves to the component's name -- SchemaRefGoType takes
	// the name straight from the $ref -- so skipping the declaration would
	// leave that name undefined.
	valRef := &openapi.Schema{Type: openapi.TypeString}

	schemas := openapi.Schemas{}
	schemas.Set("StringMap", &openapi.Schema{
		Type:                 openapi.TypeObject,
		AdditionalProperties: &openapi.AdditionalProperties{Schema: valRef},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	s := got[0]
	if s.Name != "StringMap" {
		t.Errorf("Name = %q, want StringMap", s.Name)
	}

	if s.Kind != ir.SchemaKindMap {
		t.Errorf("Kind = %v, want %v", s.Kind, ir.SchemaKindMap)
	}

	if s.MapKey != "string" || s.MapValue != "string" {
		t.Errorf("map[%s]%s, want map[string]string", s.MapKey, s.MapValue)
	}
}

func TestFromComponentSchemas_AllOf_OuterRequired(t *testing.T) {
	// Required field on the outer allOf schema must be respected.
	nameRef := &openapi.Schema{Type: openapi.TypeString}
	inlineProps := openapi.Schemas{}
	inlineProps.Set("name", nameRef)

	inlineEntry := &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: inlineProps,
	}

	schemas := openapi.Schemas{}
	schemas.Set("Child", &openapi.Schema{
		AllOf:    openapi.SchemaList{inlineEntry},
		Required: []string{"name"},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("expected 1 schema with 1 field, got %v", got)
	}

	if !got[0].Fields[0].Required {
		t.Error("expected field to be required (from outer schema Required list)")
	}
}

func TestFromComponentSchemas_EmptyTypeNoAllOf(t *testing.T) {
	// A schema with no type and no allOf should be skipped.
	schemas := openapi.Schemas{}
	schemas.Set("Unknown", &openapi.Schema{})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Errorf("expected 0 schemas, got %d", len(got))
	}
}

func TestFromComponentSchemas_AllOf_NilValueEntry(t *testing.T) {
	// An empty allOf entry contributes nothing and should be silently skipped.
	nilEntry := &openapi.Schema{}

	schemas := openapi.Schemas{}
	schemas.Set("Child", &openapi.Schema{
		AllOf: openapi.SchemaList{nilEntry},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(got))
	}

	if got[0].Kind != ir.SchemaKindAllOf {
		t.Errorf("Kind = %v, want SchemaKindAllOf", got[0].Kind)
	}

	if len(got[0].Fields) != 0 {
		t.Errorf("expected 0 fields, got %d", len(got[0].Fields))
	}
}

func TestGoTypeString(t *testing.T) {
	tests := []struct {
		gt   ir.GoType
		want string
	}{
		{ir.GoType{Name: "string"}, "string"},
		{ir.GoType{Name: "Pet", IsPointer: true}, "*Pet"},
		{ir.GoType{Name: "Pet", IsSlice: true}, "[]Pet"},
	}
	for _, tc := range tests {
		if got := tc.gt.String(); got != tc.want {
			t.Errorf("GoType%+v.String() = %q, want %q", tc.gt, got, tc.want)
		}
	}
}

func TestGoTypeNilable(t *testing.T) {
	tests := []struct {
		gt   ir.GoType
		want string
	}{
		{ir.GoType{Name: "Pet"}, "*Pet"},
		{ir.GoType{Name: "Pet", IsSlice: true}, "[]Pet"},
		{ir.GoType{Name: "Pet", IsPointer: true}, "*Pet"},
		{ir.GoType{Name: "Pet", IsArrayOfSize: 3}, "[3]Pet"},
		{ir.GoType{Name: "Pets", IsNilable: true}, "Pets"},
	}
	for _, tc := range tests {
		if got := tc.gt.Nilable(); got != tc.want {
			t.Errorf("GoType%+v.Nilable() = %q, want %q", tc.gt, got, tc.want)
		}
	}
}

func TestSchemaGoType_ArrayNilItems(t *testing.T) {
	s := &openapi.Schema{Type: openapi.TypeArray, Items: nil}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "[]any" {
		t.Errorf("got %q, want []any", got)
	}
}

func TestSchemaGoType_ObjectNoProps(t *testing.T) {
	s := &openapi.Schema{Type: openapi.TypeObject}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "struct{}" {
		t.Errorf("got %q, want any", got)
	}
}

func TestFromComponentSchemas_StructWithArrayField(t *testing.T) {
	items := &openapi.Schema{Type: openapi.TypeString}
	tagsRef := &openapi.Schema{Type: openapi.TypeArray, Items: items}

	props := openapi.Schemas{}
	props.Set("tags", tagsRef)

	schemas := openapi.Schemas{}
	schemas.Set("Pet", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) == 0 || len(got[0].Fields) == 0 {
		t.Fatal("no fields")
	}

	f := got[0].Fields[0]
	if f.Type != "[]string" {
		t.Errorf("Type = %q, want []string", f.Type)
	}

	if want := `json:"tags,omitzero"`; f.JSONTag != want {
		t.Errorf("JSONTag = %q, want %q", f.JSONTag, want)
	}
}

func TestFromComponentSchemas_StructRequiredNonString(t *testing.T) {
	countRef := &openapi.Schema{Type: openapi.TypeInteger}
	props := openapi.Schemas{}
	props.Set("count", countRef)

	schemas := openapi.Schemas{}
	schemas.Set("Stats", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
		Required:   []string{"count"},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) == 0 || len(got[0].Fields) == 0 {
		t.Fatal("no fields")
	}

	f := got[0].Fields[0]
	if f.JSONTag != `json:"count"` {
		t.Errorf("JSONTag = %q, want json:\"count\"", f.JSONTag)
	}
}

func TestFieldGoName(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"id", "ID"}, // initialism
		{"background_job_ids", "BackgroundJobIDs"}, // a plural initialism
		{"image_urls_by_size", "ImageURLsBySize"},
		{"idsx", "Idsx"},
		{"ids_urls", "IDsURLs"},
		{"apis", "APIs"},
		{"listed_apis", "ListedAPIs"},
		{"ListedAPIs", "ListedAPIs"}, // already as Go writes it, which strcase would split into ListedApIs
		{"ETFs", "ETFs"},             // any plural of capitals stays, as strcase would split it into EtFs
		{"user_name", "UserName"},
		{"_id", "UnderscoreID"},
		{"created-at", "CreatedAt"},
		{"content-type", "ContentType"},
		{"C#", "CSharp"},
		{"1080p", "OneZeroEightZeroP"},
		{"4K", "FourK"},
		{"x+y", "XPlusY"},
		{"url.path", "URLPath"}, // initialism
		{"pdf", "PDF"},
		{"error", "Err"}, // avoid colliding with the error interface's Error() method
		{"Error", "Err"},
		{"ERROR", "Err"},
		{"$ref", "Ref"}, // what a Go name cannot hold only separates words
		{"@type", "Type"},
		{"a&b", "AB"},
		{"50%", "FiveZero"},
		{"*", "U002A"}, // nothing left: its code points
		{"日本", "X日本"},  // a name not capitalized is exported all the same
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			schemas := openapi.Schemas{}
			propRef := &openapi.Schema{Type: openapi.TypeString}
			props := openapi.Schemas{}
			props.Set(tc.in, propRef)
			schemas.Set("Test", &openapi.Schema{
				Type:       openapi.TypeObject,
				Properties: props,
			})

			got, err := ir.FromComponentSchemas(schemas)
			if err != nil {
				t.Fatal(err)
			}

			if len(got) == 0 || len(got[0].Fields) == 0 {
				t.Fatal("no fields generated")
			}

			if got[0].Fields[0].Name != tc.want {
				t.Errorf("field name for %q = %q, want %q", tc.in, got[0].Fields[0].Name, tc.want)
			}
		})
	}
}

// dateTimeOrIntSchema returns a schema representing a oneOf of a date-time
// string and an integer, in the given order (0 = date-time first, 1 = int first).
func dateTimeOrIntSchema(intFirst bool) *openapi.Schema {
	dt := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateTime}

	num := &openapi.Schema{Type: openapi.TypeInteger}
	if intFirst {
		return &openapi.Schema{OneOf: openapi.SchemaList{num, dt}}
	}

	return &openapi.Schema{OneOf: openapi.SchemaList{dt, num}}
}

func TestSchemaGoType_DateTimeOrIntOneOf(t *testing.T) {
	for _, intFirst := range []bool{false, true} {
		got, err := ir.SchemaGoType(dateTimeOrIntSchema(intFirst))
		if err != nil {
			t.Fatalf("intFirst=%v: %v", intFirst, err)
		}

		if got.Name != "time.Time" {
			t.Errorf("intFirst=%v: got %q, want time.Time", intFirst, got.Name)
		}
	}
}

// A plain string beside an integer of unix time is that time written as text, as OpenDrive answers a folder's change
// time: the root's as a number, any other folder's as a string of digits.
func TestSchemaGoType_UnixTimeAsTextOneOf(t *testing.T) {
	text := &openapi.Schema{Type: openapi.TypeString}
	unix := &openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDateTime}
	number := &openapi.Schema{Type: openapi.TypeInteger}

	for name, tc := range map[string]struct {
		s    *openapi.Schema
		want string
	}{
		"unix time as text":    {&openapi.Schema{OneOf: openapi.SchemaList{text, unix}}, "time.Time"},
		"the other way round":  {&openapi.Schema{OneOf: openapi.SchemaList{unix, text}}, "time.Time"},
		"a number as text too": {&openapi.Schema{OneOf: openapi.SchemaList{text, number}}, "float64"},
	} {
		got, err := ir.SchemaGoType(tc.s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if got.Name != tc.want {
			t.Errorf("%s: got %q, want %s", name, got.Name, tc.want)
		}
	}
}

// A field of unix time as text is a time, read by the time decoder alone, not also as a number written as text.
func TestFromComponentSchemas_UnixTimeAsTextField(t *testing.T) {
	props := openapi.Schemas{}
	props.Set("DirUpdateTime", &openapi.Schema{OneOf: openapi.SchemaList{
		{Type: openapi.TypeString},
		{Type: openapi.TypeInteger, Format: openapi.FormatDateTime},
	}})

	schemas := openapi.Schemas{}
	schemas.Set("FolderList", &openapi.Schema{Type: openapi.TypeObject, Properties: props})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if f := got[0].Fields[0]; f.Type != "time.Time" || !f.IsDateTimeOrInt || f.IsStringOrNumber {
		t.Errorf("got %s, IsDateTimeOrInt %v, IsStringOrNumber %v; want a time.Time, read as a time alone",
			f.Type, f.IsDateTimeOrInt, f.IsStringOrNumber)
	}
}

func TestSchemaGoType_UnrelatedOneOfFallsBackToAny(t *testing.T) {
	// An inline (unnamed) oneOf that doesn't match the date-time+int pattern
	// has nowhere to generate a named union struct, so it falls back to any.
	// A named oneOf in this shape instead gets a real pointer-bag type — see
	// TestFromComponentSchemas_OneOfEmitsUnionType.
	a := &openapi.Schema{Type: openapi.TypeString}
	b := &openapi.Schema{Type: openapi.TypeBoolean}
	s := &openapi.Schema{OneOf: openapi.SchemaList{a, b}}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "any" {
		t.Errorf("got %q, want any", got.Name)
	}
}

func TestFromComponentSchemas_DateTimeOrIntField(t *testing.T) {
	prop := dateTimeOrIntSchema(false)
	props := openapi.Schemas{}
	props.Set("timestamp", prop)

	schemas := openapi.Schemas{}
	schemas.Set("Event", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
		Required:   []string{"timestamp"},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	f := got[0].Fields[0]
	if f.Type != "time.Time" {
		t.Errorf("Type = %q, want time.Time", f.Type)
	}

	if !f.IsDateTimeOrInt {
		t.Error("IsDateTimeOrInt = false, want true")
	}
}

func TestSchemaGoType_RefDateTimeOrIntOneOfViaRef(t *testing.T) {
	// After flattening, a date-time-or-int oneOf may live in components and be
	// reached by $ref. It should still resolve to time.Time, not a synthetic name.
	ref := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/SomeDate"}}
	ref.Ref.Value = dateTimeOrIntSchema(false)

	got, err := ir.SchemaGoType(ref)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "time.Time" {
		t.Errorf("got %q, want time.Time", got.Name)
	}
}

// anyOfUnionSchema returns an untagged-union schema like:
//
//	anyOf: [A, B, C]
//
// with no type/allOf/oneOf of its own. As a named component schema, this
// generates a pointer-bag union type (see fromUnionSchema); as an inline
// schema reached only via SchemaGoType (no name to give a struct), it falls
// back to `any`.
func anyOfUnionSchema() *openapi.Schema {
	a := &openapi.Schema{Type: openapi.TypeObject}
	a = &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/A", Value: a}}
	b := &openapi.Schema{Type: openapi.TypeObject}
	b = &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/B", Value: b}}

	return &openapi.Schema{AnyOf: openapi.SchemaList{a, b}}
}

func TestSchemaGoType_AnyOfOnly(t *testing.T) {
	// Inline (unnamed) anyOf: nowhere to generate a struct, falls back to any.
	got, err := ir.SchemaGoType(anyOfUnionSchema())
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "any" {
		t.Errorf("got %q, want any", got.Name)
	}
}

func TestSchemaGoType_RefAnyOfOnlyViaRef(t *testing.T) {
	// A named anyOf union reached via $ref resolves to its own generated
	// pointer-bag type name, not `any` — see TestFromComponentSchemas_AnyOfEmitsUnionType.
	ref := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/SomeUnion"}}
	ref.Ref.Value = anyOfUnionSchema()

	got, err := ir.SchemaGoType(ref)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "SomeUnion" {
		t.Errorf("got %q, want SomeUnion", got.Name)
	}
}

func TestFromComponentSchemas_AnyOfEmitsUnionType(t *testing.T) {
	schemas := openapi.Schemas{}
	schemas.Set("SomeUnion", anyOfUnionSchema())

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d: %+v", len(got), got)
	}

	s := got[0]
	if s.Kind != ir.SchemaKindUnion {
		t.Errorf("Kind = %v, want SchemaKindUnion", s.Kind)
	}

	if s.IsOneOf {
		t.Error("IsOneOf = true, want false for anyOf")
	}

	if len(s.UnionVariants) != 2 {
		t.Fatalf("expected 2 variants, got %d: %+v", len(s.UnionVariants), s.UnionVariants)
	}

	if s.UnionVariants[0].FieldName != "A" || s.UnionVariants[0].Type != "A" {
		t.Errorf("UnionVariants[0] = %+v, want {FieldName:A Type:A}", s.UnionVariants[0])
	}

	if s.UnionVariants[1].FieldName != "B" || s.UnionVariants[1].Type != "B" {
		t.Errorf("UnionVariants[1] = %+v, want {FieldName:B Type:B}", s.UnionVariants[1])
	}
}

func TestFromComponentSchemas_OneOfEmitsUnionType(t *testing.T) {
	a := &openapi.Schema{Type: openapi.TypeObject}
	a = &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Card", Value: a}}
	b := &openapi.Schema{Type: openapi.TypeObject}
	b = &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Bank", Value: b}}

	schemas := openapi.Schemas{}
	schemas.Set("Payment", &openapi.Schema{OneOf: openapi.SchemaList{a, b}})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 schema, got %d: %+v", len(got), got)
	}

	s := got[0]
	if s.Kind != ir.SchemaKindUnion {
		t.Errorf("Kind = %v, want SchemaKindUnion", s.Kind)
	}

	if !s.IsOneOf {
		t.Error("IsOneOf = false, want true for oneOf")
	}

	if len(s.UnionVariants) != 2 {
		t.Fatalf("expected 2 variants, got %d: %+v", len(s.UnionVariants), s.UnionVariants)
	}

	if s.UnionVariants[0].FieldName != "Card" {
		t.Errorf("UnionVariants[0].FieldName = %q, want Card", s.UnionVariants[0].FieldName)
	}

	if s.UnionVariants[1].FieldName != "Bank" {
		t.Errorf("UnionVariants[1].FieldName = %q, want Bank", s.UnionVariants[1].FieldName)
	}
}

func TestFromComponentSchemas_OneOfVariantFieldNameCollision(t *testing.T) {
	// Two variants that resolve to the same base field name get deduped.
	a := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatUUID}
	b := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatUUID}

	schemas := openapi.Schemas{}
	schemas.Set("Either", &openapi.Schema{OneOf: openapi.SchemaList{a, b}})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].UnionVariants) != 2 {
		t.Fatalf("unexpected schemas: %+v", got)
	}

	if got[0].UnionVariants[0].FieldName != "UUID" {
		t.Errorf("UnionVariants[0].FieldName = %q, want UUID", got[0].UnionVariants[0].FieldName)
	}

	if got[0].UnionVariants[1].FieldName != "UUID2" {
		t.Errorf("UnionVariants[1].FieldName = %q, want UUID2", got[0].UnionVariants[1].FieldName)
	}
}

func TestFromSchema_DateTimeOrIntOneOfNamedSchemaEmitsNothing(t *testing.T) {
	// A named component whose whole schema is the date-time-or-int oneOf
	// pattern still emits no schema of its own — $ref resolution redirects
	// straight to time.Time (see TestSchemaRefGoType_DateTimeOrIntOneOfViaRef).
	schemas := openapi.Schemas{}
	schemas.Set("SomeDate", dateTimeOrIntSchema(false))

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Fatalf("expected no named schema for the date-time-or-int oneOf, got %+v", got)
	}
}

func TestSchemaGoType_AnyOfWithAllOfIsNotAnyOfOnly(t *testing.T) {
	// allOf alongside anyOf means this isn't a pure untagged union; the
	// existing "unsupported schema type" error should still surface.
	s := anyOfUnionSchema()
	s.AllOf = openapi.SchemaList{&openapi.Schema{Type: openapi.TypeObject}}
	if _, err := ir.SchemaGoType(s); err == nil {
		t.Fatal("expected error for anyOf combined with allOf")
	}
}

func TestFromComponentSchemas_PlainDateTimeFieldNotFlagged(t *testing.T) {
	// A regular string+date-time property must not set IsDateTimeOrInt.
	prop := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateTime}
	props := openapi.Schemas{}
	props.Set("createdAt", prop)

	schemas := openapi.Schemas{}
	schemas.Set("Event", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	if got[0].Fields[0].IsDateTimeOrInt {
		t.Error("plain date-time field: IsDateTimeOrInt = true, want false")
	}
}

func TestFromComponentSchemas_UnixTimeField(t *testing.T) {
	prop := &openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDateTime}
	props := openapi.Schemas{}
	props.Set("created_at", prop)

	schemas := openapi.Schemas{}
	schemas.Set("Event", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
		Required:   []string{"created_at"},
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	f := got[0].Fields[0]
	if f.Type != "time.Time" {
		t.Errorf("Type = %q, want time.Time", f.Type)
	}

	if !f.IsUnix {
		t.Error("IsUnix = false, want true")
	}
}

func TestFromComponentSchemas_PlainDateTimeFieldNotUnixTime(t *testing.T) {
	// A regular string+date-time property must not set IsUnix either.
	prop := &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateTime}
	props := openapi.Schemas{}
	props.Set("createdAt", prop)

	schemas := openapi.Schemas{}
	schemas.Set("Event", &openapi.Schema{
		Type:       openapi.TypeObject,
		Properties: props,
	})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if got[0].Fields[0].IsUnix {
		t.Error("plain date-time field: IsUnix = true, want false")
	}
}

func TestFromComponentSchemas_UnionFieldNamesUnique(t *testing.T) {
	t.Parallel()

	var schemas openapi.Schemas
	schemas.Set("fooOneOf2", &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{}})
	schemas.Set("fooOneOf", &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{}})
	schemas.Set("Union", &openapi.Schema{OneOf: openapi.SchemaList{
		makeNamedRef("fooOneOf2"), makeNamedRef("fooOneOf"), makeNamedRef("fooOneOf"),
	}})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range got {
		if s.Name != "Union" {
			continue
		}

		var names []string
		for _, v := range s.UnionVariants {
			names = append(names, v.FieldName)
		}

		if want := "FooOneOf2 FooOneOf FooOneOf3"; strings.Join(names, " ") != want {
			t.Errorf("got %v, want %s", names, want)
		}
	}
}

func TestSchemaGoType_RefAlias(t *testing.T) {
	t.Parallel()

	target := &openapi.Schema{Type: openapi.TypeObject}
	alias := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Target", Value: target}}
	s := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Alias", Value: alias}}

	got, err := ir.SchemaGoType(s)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "Target" {
		t.Errorf("got %q, want Target", got.Name)
	}
}

func TestSchemaGoType_ComponentName(t *testing.T) {
	t.Parallel()

	for identifier, want := range map[string]string{
		"#/components/schemas/Keypoint-Input": "KeypointInput",
		"#/components/schemas/a.b-c":          "aBC",
		"#/components/schemas/Pet":            "Pet",
	} {
		got, err := ir.SchemaGoType(&openapi.Schema{Ref: &openapi.SchemaRef{Identifier: identifier, Value: &openapi.Schema{Type: openapi.TypeObject}}})
		if err != nil {
			t.Fatal(err)
		}

		if got.Name != want {
			t.Errorf("%s: got %q, want %q", identifier, got.Name, want)
		}
	}

	// a component's x-go-name names it where it is referenced too
	renamed := &openapi.Schema{Type: openapi.TypeObject, Extensions: jsontext.Value(`{"x-go-name":"Renamed"}`)}

	got, err := ir.SchemaGoType(&openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Original", Value: renamed}})
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "Renamed" {
		t.Errorf("got %q, want Renamed", got.Name)
	}
}

func TestSchemaGoType_ComponentWithoutType(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		target *openapi.Schema
		want   string
	}{
		"empty schema": {&openapi.Schema{}, "any"},
		"null":         {&openapi.Schema{Type: openapi.TypeNull}, "*struct{}"},
	} {
		got, err := ir.SchemaGoType(&openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/X", Value: tc.target}})
		if err != nil {
			t.Fatal(err)
		}

		if got.String() != tc.want {
			t.Errorf("%s: got %q, want %q", name, got.String(), tc.want)
		}
	}
}

func TestFromComponentSchemas_EnumConstNames(t *testing.T) {
	t.Parallel()

	var schemas openapi.Schemas
	schemas.Set("Method", &openapi.Schema{Type: openapi.TypeString, Enum: []jsontext.Value{
		jsontext.Value(`"Modify current layer"`),
		jsontext.Value(`"Modify current layer, only changes"`),
		jsontext.Value(`"Don't stop!"`),
	}})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, v := range got[0].EnumValues {
		names = append(names, v.GoName)
	}

	if want := "MethodModifyCurrentLayer MethodModifyCurrentLayerOnlyChanges MethodDontStop"; strings.Join(names, " ") != want {
		t.Errorf("got %v, want %s", names, want)
	}
}

func TestEnumConstNames(t *testing.T) {
	t.Parallel()

	// every member a Go name, though its value is not one, and no two the same
	values := []string{"S-3", "10-K", "S-3/A", "A|B", "A B", "*", "", "ABC", "A_B"}
	want := []string{"TS3", "TOneZeroK", "TS3A", "TAB", "TAB2", "TU002A", "TEmpty", "TABC", "TA_B"}

	enum := make([]jsontext.Value, len(values))
	for i, v := range values {
		enum[i] = jsontext.Value(strconv.Quote(v))
	}

	schemas := openapi.Schemas{}
	schemas.Set("T", &openapi.Schema{Type: openapi.TypeString, Enum: enum})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	for i, ev := range got[0].EnumValues {
		if ev.GoName != want[i] {
			t.Errorf("%q: got %s, want %s", values[i], ev.GoName, want[i])
		}
	}
}

// A property that is a $ref may name its field with an x-go-name of its own, beside the reference, as it may describe
// itself: many properties of one component type each get their own name.
func TestFromComponentSchemas_XGoNameBesideRef(t *testing.T) {
	value := &openapi.Schema{Type: openapi.TypeObject}

	props := openapi.Schemas{}
	props.Set("netliquidation", &openapi.Schema{
		Ref:        &openapi.SchemaRef{Identifier: "#/components/schemas/SummaryValue", Value: value},
		Extensions: jsontext.Value(`{"x-go-name":"NetLiquidation"}`),
	})

	schemas := openapi.Schemas{}
	schemas.Set("Summary", &openapi.Schema{Type: openapi.TypeObject, Properties: props})

	got, err := ir.FromComponentSchemas(schemas)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || len(got[0].Fields) != 1 {
		t.Fatalf("unexpected schemas/fields: %+v", got)
	}

	if f := got[0].Fields[0]; f.Name != "NetLiquidation" || f.JSONName != "netliquidation" {
		t.Errorf("got field %q (json %q), want NetLiquidation (json netliquidation)", f.Name, f.JSONName)
	}
}
