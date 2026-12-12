package ir_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

// unixDoc is a document whose component schemas are those given, one referred to by an operation.
func unixDoc(schemas map[string]*openapi.Schema) *openapi.Document {
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    &openapi.Info{Title: "T", Version: "1"},
		Servers: openapi.Servers{{URL: "https://example.com"}},
	}

	doc.Components.Schemas = openapi.Schemas{}
	for name, s := range schemas {
		doc.Components.Schemas.Set(name, s)
	}

	op := &openapi.Operation{OperationID: "listEvents"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "", nil))

	doc.Paths = openapi.Paths{}
	doc.Paths.Set("/events", &openapi.PathItem{Get: op})

	return doc
}

// object is an object schema requiring all of props, given as name and schema in turn.
func object(props ...any) *openapi.Schema {
	s := &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{}}

	for i := 0; i < len(props); i += 2 {
		name := props[i].(string)
		s.Properties.Set(name, props[i+1].(*openapi.Schema))
		s.Required = append(s.Required, name)
	}

	return s
}

func intDate() *openapi.Schema {
	return &openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDate}
}

func strDate() *openapi.Schema {
	return &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDate}
}

func TestUnix_AllIntegers(t *testing.T) {
	t.Parallel()

	// every date an integer: one marshaler writes them all
	irDoc, err := ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"Event": object("raw", intDate(), "at", &openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDateTime}),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if !irDoc.HasUnixDateFields || !irDoc.HasUnixTimeFields || irDoc.UnixDateMembers != nil || irDoc.UnixTimeMembers != nil {
		t.Errorf("got package-wide date %t, time %t, members %v and %v; want true, none",
			irDoc.HasUnixDateFields, irDoc.HasUnixTimeFields, irDoc.UnixDateMembers, irDoc.UnixTimeMembers)
	}

	if got := irDoc.Schemas[0].Fields[0].Type; got != "civil.Date" {
		t.Errorf("an integer date is a %s, want civil.Date", got)
	}
}

func TestUnix_AmongStrings(t *testing.T) {
	t.Parallel()

	// dates of both forms: the members holding integers are named, an array of them too
	irDoc, err := ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"Meta": object("expires", intDate(), "day", strDate(), "raws", &openapi.Schema{Type: openapi.TypeArray, Items: intDate()}),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"expires", "raws"}; irDoc.HasUnixDateFields || !reflect.DeepEqual(irDoc.UnixDateMembers, want) {
		t.Errorf("got package-wide %t and members %v, want false and %v", irDoc.HasUnixDateFields, irDoc.UnixDateMembers, want)
	}
}

func TestUnix_AmongStrings_SameName(t *testing.T) {
	t.Parallel()

	// a name holding an integer date in one schema and a string one in another: the schema of the integer reads and
	// writes it itself, and no package-wide option names it
	irDoc, err := ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"A": object("day", intDate()),
		"B": object("day", strDate()),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	want := []ir.Scoped{{Marshaler: `jsonutil.DateMarshalIntUnixFor("day")`, Unmarshaler: `jsonutil.DateUnmarshalIntUnixFor("day")`}}

	for _, s := range irDoc.Schemas {
		switch {
		case s.Name == "A" && !reflect.DeepEqual(s.Scoped, want):
			t.Errorf("A: got %v, want %v", s.Scoped, want)
		case s.Name == "B" && s.Scoped != nil:
			t.Errorf("B: got %v, want none", s.Scoped)
		}
	}

	if irDoc.HasUnixDateFields || irDoc.UnixDateMembers != nil {
		t.Errorf("got package-wide %t and members %v, want neither", irDoc.HasUnixDateFields, irDoc.UnixDateMembers)
	}

	// one that holds, within it, the name in the other form cannot read both: it fails
	b := object("day", strDate())

	_, err = ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"A": object("day", intDate(), "b", &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/B", Value: b}}),
		"B": b,
	}), "pkg", "", false, false)
	if err == nil || !strings.Contains(err.Error(), "within it holds one in another form") {
		t.Errorf("got %v, want an error saying why", err)
	}
}

func TestUnix_Tuple(t *testing.T) {
	t.Parallel()

	intTime := func() *openapi.Schema {
		return &openapi.Schema{Type: openapi.TypeInteger, Format: openapi.FormatDateTime}
	}
	tuple := &openapi.Schema{Type: openapi.TypeArray, PrefixItems: openapi.SchemaList{{Type: openapi.TypeString}, intTime()}}

	// every date-time an integer, one at a tuple's position: one marshaler writes them all
	irDoc, err := ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"State":  tuple,
		"States": object("time", intTime()),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if !irDoc.HasUnixTimeFields || irDoc.UnixTimeMembers != nil {
		t.Errorf("got package-wide %t and members %v, want true and none", irDoc.HasUnixTimeFields, irDoc.UnixTimeMembers)
	}

	// among strings, a position has no member name to be told apart by: it fails, saying why
	_, err = ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"State": tuple,
		"Meta":  object("created", &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateTime}),
	}), "pkg", "", false, false)
	if err == nil || !strings.Contains(err.Error(), "tuple") {
		t.Errorf("got %v, want an error saying why", err)
	}
}

func TestDateBasic(t *testing.T) {
	t.Parallel()

	basic := func() *openapi.Schema {
		return &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatDateBasic}
	}

	// every date in ISO 8601's basic form: one marshaler writes them all
	irDoc, err := ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"Event": object("day", basic()),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if !irDoc.HasBasicDateFields || irDoc.BasicDateMembers != nil {
		t.Errorf("got package-wide %t and members %v, want true and none", irDoc.HasBasicDateFields, irDoc.BasicDateMembers)
	}

	if f := irDoc.Schemas[0].Fields[0]; f.Type != "civil.Date" || !f.IsDateBasic {
		t.Errorf("got %s, basic form %t; want civil.Date in it", f.Type, f.IsDateBasic)
	}

	// beside an integer date: each form is named by its members
	irDoc, err = ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"Event": object("day", basic(), "raw", intDate()),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(irDoc.BasicDateMembers, []string{"day"}) || !reflect.DeepEqual(irDoc.UnixDateMembers, []string{"raw"}) ||
		irDoc.HasBasicDateFields || irDoc.HasUnixDateFields {
		t.Errorf("got basic %v and integer %v, want [day] and [raw], neither package-wide", irDoc.BasicDateMembers, irDoc.UnixDateMembers)
	}

	// one name in two forms: the schema of the basic form reads and writes it itself
	irDoc, err = ir.FromDocument(unixDoc(map[string]*openapi.Schema{
		"A": object("day", basic()),
		"B": object("day", strDate()),
	}), "pkg", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if irDoc.BasicDateMembers != nil || !irDoc.HasScoped() {
		t.Errorf("got basic members %v and scoped %t, want none and true", irDoc.BasicDateMembers, irDoc.HasScoped())
	}
}
