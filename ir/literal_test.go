package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestDocument_MinimalLiteral(t *testing.T) {
	t.Parallel()

	doc := ir.Document{Schemas: []ir.Schema{
		{Name: "Body", Kind: ir.SchemaKindStruct, Fields: []ir.Field{
			{Name: "User", Type: "User", Required: true},
			{Name: "Note", Type: "string", Required: true},
			{Name: "Other", Type: "*User"},
		}},
		{Name: "User", Kind: ir.SchemaKindUnion, UnionVariants: []ir.UnionVariant{
			{FieldName: "ByID", Type: "ByID"}, {FieldName: "String", Type: "string"},
		}},
		{Name: "ByID", Kind: ir.SchemaKindStruct, Fields: []ir.Field{{Name: "ID", Type: "string", Required: true}}},
		{Name: "Plain", Kind: ir.SchemaKindStruct},
		{Name: "Wrapper", Kind: ir.SchemaKindUnion, UnionVariants: []ir.UnionVariant{{FieldName: "Body", Type: "Body"}}},
		{Name: "Paint", Kind: ir.SchemaKindStruct, Fields: []ir.Field{{Name: "Color", Type: "Color", Required: true}}},
		{Name: "Color", Kind: ir.SchemaKindEnum, Type: "string", EnumValues: []ir.EnumValue{
			{GoName: "ColorRed", Value: "red", Literal: `"red"`}, {GoName: "ColorBlue", Value: "blue", Literal: `"blue"`},
		}},
		{
			Name: "Block", Kind: ir.SchemaKindStruct, Fields: []ir.Field{{Name: "Type", Type: "Color", Required: true}},
			Tagged: &ir.Tagged{Tag: "type", Field: "Type", Type: "Color", Values: []ir.TaggedValue{{Value: "blue"}}},
		},
		{Name: "Name", Kind: ir.SchemaKindAlias, Type: "string"},
		{Name: "Names", Kind: ir.SchemaKindAlias, Type: "[]Name"},
	}}

	for goType, want := range map[string]string{
		"Body":  "Body{User: User{ByID: new(ByID)}}",
		"User":  "User{ByID: new(ByID)}",
		"Plain": "Plain{}",
		// a variant that sets something is a pointer to its literal
		"Wrapper": "Wrapper{Body: &Body{User: User{ByID: new(ByID)}}}",
		"[]int":   "[]int{}",
		// an enum's zero value is no member
		"Paint": "Paint{Color: ColorRed}",
		// the tag is set once, to the value of the alternative the literal sets
		"Block": `Block{Type: "blue"}`,
		// a composite literal builds no scalar
		"string": "*new(string)",
		"any":    "*new(any)",
		"Name":   "*new(Name)",
		"Names":  "Names{}",
	} {
		if got := doc.MinimalLiteral(goType); got != want {
			t.Errorf("%s: got %s, want %s", goType, got, want)
		}
	}
}
