package ir_test

import (
	"encoding/json/jsontext"
	"net/http"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func makeNamedRef(name string) *openapi.Schema {
	// a stand-in for a named object; an empty one would mean a body with nothing in it
	value := &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{}}
	value.Properties.Set("id", &openapi.Schema{Type: openapi.TypeString})

	return &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/" + name, Value: value}}
}

func makeParam(name string, in openapi.ParameterLocation, required bool, schema *openapi.Schema) *openapi.ParameterRef {
	p := &openapi.ParameterRef{}
	p.Value = &openapi.Parameter{
		Name:     name,
		In:       in,
		Required: required,
		Schema:   schema,
	}

	return p
}

func makeResponse(desc, contentType string, schemaRef *openapi.Schema) *openapi.ResponseRef {
	r := &openapi.ResponseRef{}
	r.Value = &openapi.Response{Description: desc}
	if schemaRef != nil {
		mt := &openapi.MediaType{Schema: schemaRef}
		c := openapi.Content{}
		c.Set(openapi.MediaRange(contentType), mt)
		r.Value.Content = c
	}

	return r
}

func TestFromOperation_Basic(t *testing.T) {
	op := &openapi.Operation{
		OperationID: "listPets",
		Summary:     "List all pets",
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("PetList")))

	got, err := ir.FromOperation("/pets", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "ListPets" {
		t.Errorf("Name = %q, want ListPets", got.Name)
	}

	if got.Method != http.MethodGet {
		t.Errorf("Method = %q, want GET", got.Method)
	}

	if got.PathTemplate != "/pets" {
		t.Errorf("PathTemplate = %q, want /pets", got.PathTemplate)
	}

	if got.Summary != "List all pets" {
		t.Errorf("Summary = %q, want 'List all pets'", got.Summary)
	}

	if got.HasParams {
		t.Error("HasParams = true, want false")
	}

	if got.SuccessReturn == nil || got.SuccessReturn.Name != "PetList" {
		t.Errorf("SuccessReturn = %v, want &GoType{Name:PetList}", got.SuccessReturn)
	}

	if len(got.Responses) != 1 {
		t.Fatalf("Responses len = %d, want 1", len(got.Responses))
	}

	if got.Responses[0].GoConstant != "http.StatusOK" {
		t.Errorf("GoConstant = %q, want http.StatusOK", got.Responses[0].GoConstant)
	}
}

func TestFromOperation_RawBytesSuccess(t *testing.T) {
	// A success response with no JSON media type (e.g. text/plain) is
	// exposed as a raw []byte read from the body, not a JSON-decoded type.
	op := &openapi.Operation{OperationID: "getLlmsTxt"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "text/plain", makeNamedRef("Unused")))

	got, err := ir.FromOperation("/llms.txt", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.SuccessReturn == nil || got.SuccessReturn.String() != "[]byte" {
		t.Fatalf("SuccessReturn = %v, want []byte", got.SuccessReturn)
	}

	if !got.RawBytesSuccess {
		t.Error("RawBytesSuccess = false, want true")
	}

	if len(got.Responses) != 1 {
		t.Fatalf("Responses len = %d, want 1", len(got.Responses))
	}

	if !got.Responses[0].IsRawBytes {
		t.Error("Responses[0].IsRawBytes = false, want true")
	}

	if got.Responses[0].ContentType != "text/plain" {
		t.Errorf("Responses[0].ContentType = %q, want text/plain", got.Responses[0].ContentType)
	}
}

func TestFromOperation_RawBytesErrorOnly(t *testing.T) {
	// A non-success response with no JSON media type is raw bytes too, but
	// doesn't make the operation's SuccessReturn itself raw bytes.
	op := &openapi.Operation{OperationID: "getThing"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("Thing")))
	op.Responses.Set("403", makeResponse("Forbidden", "text/html", makeNamedRef("Unused")))

	got, err := ir.FromOperation("/thing", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.SuccessReturn == nil || got.SuccessReturn.Name != "Thing" {
		t.Fatalf("SuccessReturn = %v, want &GoType{Name:Thing}", got.SuccessReturn)
	}

	if got.RawBytesSuccess {
		t.Error("RawBytesSuccess = true, want false (success response is JSON)")
	}

	if len(got.Responses) != 2 {
		t.Fatalf("Responses len = %d, want 2", len(got.Responses))
	}

	errResp := got.Responses[1]
	if !errResp.IsRawBytes {
		t.Error("Responses[1].IsRawBytes = false, want true")
	}

	if errResp.GoType == nil || errResp.GoType.String() != "[]byte" {
		t.Errorf("Responses[1].GoType = %v, want []byte", errResp.GoType)
	}

	if errResp.ContentType != "text/html" {
		t.Errorf("Responses[1].ContentType = %q, want text/html", errResp.ContentType)
	}
}

func TestFromOperation_JSONPreferredOverRawBytes(t *testing.T) {
	// When a response declares both a JSON and a non-JSON media type, JSON wins.
	op := &openapi.Operation{OperationID: "getThing"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	r := &openapi.Response{Description: "OK"}
	r.Content = openapi.Content{}
	r.Content.Set("text/plain", &openapi.MediaType{})
	r.Content.Set("application/json", &openapi.MediaType{Schema: makeNamedRef("Thing")})
	rRef := &openapi.ResponseRef{Value: r}
	op.Responses.Set("200", rRef)

	got, err := ir.FromOperation("/thing", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.RawBytesSuccess {
		t.Error("RawBytesSuccess = true, want false (JSON media type present)")
	}

	if got.Responses[0].IsRawBytes {
		t.Error("Responses[0].IsRawBytes = true, want false")
	}

	if got.Responses[0].ContentType != "application/json" {
		t.Errorf("Responses[0].ContentType = %q, want application/json", got.Responses[0].ContentType)
	}
}

// TestFromOperation_PluralInitialismName: an operation ID that writes a plural initialism as Go does keeps it, and one
// that writes it as a word gets it, both ListAPIs, not ListApIs.
func TestFromOperation_PluralInitialismName(t *testing.T) {
	for _, id := range []string{"ListAPIs", "listApis", "list_apis"} {
		op := &openapi.Operation{OperationID: id, Responses: openapi.OperationResponses{}} //nolint:exhaustive

		got, err := ir.FromOperation("/apis", nil, "GET", op, nil)
		if err != nil {
			t.Fatal(err)
		}

		if got.Name != "ListAPIs" {
			t.Errorf("%s: Name = %q, want ListAPIs", id, got.Name)
		}
	}
}

func TestFromOperation_PathParam(t *testing.T) {
	params := openapi.ParameterList{
		makeParam("petId", openapi.ParameterLocationPath, true, &openapi.Schema{Type: openapi.TypeInteger}),
	}

	op := &openapi.Operation{
		OperationID: "getPetById",
		Parameters:  params,
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("Pet")))

	got, err := ir.FromOperation("/pets/{petId}", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.PathParams) != 1 {
		t.Fatalf("PathParams len = %d, want 1", len(got.PathParams))
	}

	p := got.PathParams[0]
	if p.GoName != "petID" {
		t.Errorf("GoName = %q, want petID", p.GoName)
	}

	if p.Type != "int" {
		t.Errorf("Type = %q, want int", p.Type)
	}

	if got, want := p.FormatExpr(), "strconv.Itoa(petID)"; got != want {
		t.Errorf("FormatExpr = %q, want %q", got, want)
	}

	if !p.Required {
		t.Error("Required = false, want true")
	}

	// JoinPathArgs: ["pets", strconv.Itoa(petID)]
	if len(got.JoinPathArgs) != 2 {
		t.Fatalf("JoinPathArgs len = %d, want 2", len(got.JoinPathArgs))
	}

	if got.JoinPathArgs[0] != `"pets"` {
		t.Errorf("JoinPathArgs[0] = %q, want \"pets\"", got.JoinPathArgs[0])
	}

	if got.JoinPathArgs[1] != "strconv.Itoa(petID)" {
		t.Errorf("JoinPathArgs[1] = %q, want strconv.Itoa(petID)", got.JoinPathArgs[1])
	}
}

// TestFromOperation_PathParamEnumRef covers a path parameter whose schema is
// a $ref to a named enum component (what flatten leaves behind for an enum
// declared inline in the source spec): the parameter's own Go type must be
// the generated enum type, not the "string" its underlying schema resolves
// to when the $ref is ignored.
func TestFromOperation_PathParamEnumRef(t *testing.T) {
	statusRef := &openapi.Schema{
		Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Status", Value: &openapi.Schema{
			Type: openapi.TypeString,
			Enum: []jsontext.Value{jsontext.Value(`"active"`), jsontext.Value(`"archived"`)},
		}},
	}

	params := openapi.ParameterList{{
		Value: &openapi.Parameter{
			Name:     "status",
			In:       openapi.ParameterLocationPath,
			Required: true,
			Schema:   statusRef,
		},
	}}

	op := &openapi.Operation{OperationID: "getByStatus", Parameters: params}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("Pet")))

	got, err := ir.FromOperation("/pets/{status}", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.PathParams) != 1 {
		t.Fatalf("PathParams len = %d, want 1", len(got.PathParams))
	}

	p := got.PathParams[0]
	if p.Type != "Status" {
		t.Errorf("Type = %q, want Status", p.Type)
	}

	if !p.IsEnum {
		t.Error("IsEnum = false, want true")
	}
}

// TestFromOperation_EnumParamNotZeroFormatExpr covers a query parameter
// whose schema is a $ref to a named string enum component: NotZero and
// FormatExpr must switch on the enum's underlying string representation,
// not fall through to their numeric-zero-value default -- which produces
// code that fails to compile (`params.Status != 0` for a string-kind type).
func TestFromOperation_EnumParamNotZeroFormatExpr(t *testing.T) {
	statusRef := &openapi.Schema{
		Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Status", Value: &openapi.Schema{
			Type: openapi.TypeString,
			Enum: []jsontext.Value{jsontext.Value(`"active"`), jsontext.Value(`"archived"`)},
		}},
	}

	params := openapi.ParameterList{{
		Value: &openapi.Parameter{
			Name:   "status",
			In:     openapi.ParameterLocationQuery,
			Schema: statusRef,
		},
	}}

	op := &openapi.Operation{OperationID: "listPets", Parameters: params}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("PetList")))

	got, err := ir.FromOperation("/pets", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.QueryParams) != 1 {
		t.Fatalf("QueryParams len = %d, want 1", len(got.QueryParams))
	}

	status := got.QueryParams[0]
	if status.Type != "Status" {
		t.Fatalf("Type = %q, want Status", status.Type)
	}

	if got, want := status.NotZero(), `params.Status != ""`; got != want {
		t.Errorf("NotZero = %q, want %q", got, want)
	}

	if got, want := status.FormatExpr(), "string(params.Status)"; got != want {
		t.Errorf("FormatExpr = %q, want %q", got, want)
	}
}

// TestFromOperation_NamedScalarParamNotZeroFormatExpr covers a query
// parameter whose schema is a $ref to a named scalar component that is not
// an enum (what flatten leaves behind for any reusable, non-struct schema,
// e.g. a "TrackingID" alias for a plain string): NotZero and FormatExpr must
// switch on the type it was declared from just the same as for an enum --
// the bug was never about enums specifically, but about any generated name
// standing in for a builtin.
func TestFromOperation_NamedScalarParamNotZeroFormatExpr(t *testing.T) {
	trackingIDRef := &openapi.Schema{Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/TrackingID", Value: &openapi.Schema{Type: openapi.TypeString}}}

	params := openapi.ParameterList{{
		Value: &openapi.Parameter{
			Name:   "tracking_id",
			In:     openapi.ParameterLocationQuery,
			Schema: trackingIDRef,
		},
	}}

	op := &openapi.Operation{OperationID: "listPets", Parameters: params}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("PetList")))

	got, err := ir.FromOperation("/pets", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.QueryParams) != 1 {
		t.Fatalf("QueryParams len = %d, want 1", len(got.QueryParams))
	}

	trackingID := got.QueryParams[0]
	if trackingID.Type != "TrackingID" {
		t.Fatalf("Type = %q, want TrackingID", trackingID.Type)
	}

	if trackingID.IsEnum {
		t.Error("IsEnum = true, want false")
	}

	if got, want := trackingID.NotZero(), `params.TrackingID != ""`; got != want {
		t.Errorf("NotZero = %q, want %q", got, want)
	}

	if got, want := trackingID.FormatExpr(), "string(params.TrackingID)"; got != want {
		t.Errorf("FormatExpr = %q, want %q", got, want)
	}
}

func TestFromOperation_QueryParams(t *testing.T) {
	params := openapi.ParameterList{
		makeParam("limit", openapi.ParameterLocationQuery, false, &openapi.Schema{Type: openapi.TypeInteger}),
		makeParam("status", openapi.ParameterLocationQuery, false, &openapi.Schema{
			Type: openapi.TypeString,
			Enum: []jsontext.Value{jsontext.Value(`"active"`), jsontext.Value(`"inactive"`)},
		}),
	}

	op := &openapi.Operation{
		OperationID: "listPets",
		Parameters:  params,
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("PetList")))

	got, err := ir.FromOperation("/pets", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.QueryParams) != 2 {
		t.Fatalf("QueryParams len = %d, want 2", len(got.QueryParams))
	}

	if got.ParamStructName != "ListPetsParams" {
		t.Errorf("ParamStructName = %q, want ListPetsParams", got.ParamStructName)
	}

	if !got.HasParams {
		t.Error("HasParams = false, want true")
	}

	limit := got.QueryParams[0]
	if got, want := limit.NotZero(), "params.Limit != nil"; got != want {
		t.Fatalf("NotZero = %q, want %q", got, want)
	}

	status := got.QueryParams[1]
	if !status.IsEnum {
		t.Error("IsEnum = false for enum param, want true")
	}
}

// TestFromOperation_ObjectQueryParam covers what golden cannot hold: a free-form object, which holds whatever the
// query does as strings, and a member that is no single value, which no style can write.
func TestFromOperation_ObjectQueryParam(t *testing.T) {
	op := func(schema *openapi.Schema) *openapi.Operation {
		op := &openapi.Operation{
			OperationID: "find",
			Parameters:  openapi.ParameterList{makeParam("filter", openapi.ParameterLocationQuery, false, schema)},
		}
		op.Responses = openapi.OperationResponses{} //nolint:exhaustive
		op.Responses.Set("204", makeResponse("ok", "", nil))

		return op
	}

	got, err := ir.FromOperation("/find", nil, "GET", op(&openapi.Schema{Type: openapi.TypeObject}), nil)
	if err != nil {
		t.Fatal(err)
	}

	if p := got.QueryParams[0]; p.Type != "map[string]string" || p.MapValue == nil || p.MapValue.Type != "string" {
		t.Errorf("free-form: got type %s and value %+v, want a map of strings", p.Type, p.MapValue)
	}

	nested := &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{}}
	nested.Properties.Set("tags", &openapi.Schema{Type: openapi.TypeArray, Items: &openapi.Schema{Type: openapi.TypeString}})

	if _, err := ir.FromOperation("/find", nil, "GET", op(nested), nil); err == nil {
		t.Error("an array member: got no error")
	}
}

// TestFromOperation_QueryParamRefDescriptionOverride covers a $ref'd
// parameter whose reference carries its own sibling "description", which the
// spec says overrides the referenced component's own -- and which must not
// leak onto the shared component itself, since another operation referencing
// the same component (unresolvedParam here, standing in for
// #/components/parameters/foo) must still see its own description.
func TestFromOperation_QueryParamRefDescriptionOverride(t *testing.T) {
	sharedParam := &openapi.Parameter{
		Name:        "foo",
		In:          openapi.ParameterLocationQuery,
		Description: "the component's own description",
		Schema:      &openapi.Schema{Type: openapi.TypeString},
	}

	withOverride := &openapi.ParameterRef{
		Value: sharedParam,
		Ref: &openapi.Reference{
			Identifier:  "#/components/parameters/foo",
			Description: "Description for foo",
		},
	}

	op := &openapi.Operation{
		OperationID: "getFoo",
		Parameters:  openapi.ParameterList{withOverride},
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", nil))

	got, err := ir.FromOperation("/foo", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.QueryParams) != 1 {
		t.Fatalf("QueryParams len = %d, want 1", len(got.QueryParams))
	}

	if d := got.QueryParams[0].Description; d != "Description for foo" {
		t.Errorf("Description = %q, want the $ref's override", d)
	}

	if sharedParam.Description != "the component's own description" {
		t.Errorf("shared component's own Description was overwritten: %q", sharedParam.Description)
	}

	// A second operation referencing the same component without its own
	// override must still see the component's own description.
	withoutOverride := &openapi.ParameterRef{
		Value: sharedParam,
		Ref:   &openapi.Reference{Identifier: "#/components/parameters/foo"},
	}

	op2 := &openapi.Operation{
		OperationID: "getBar",
		Parameters:  openapi.ParameterList{withoutOverride},
	}
	op2.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op2.Responses.Set("200", makeResponse("OK", "application/json", nil))

	got2, err := ir.FromOperation("/bar", nil, "GET", op2, nil)
	if err != nil {
		t.Fatal(err)
	}

	if d := got2.QueryParams[0].Description; d != "the component's own description" {
		t.Errorf("Description = %q, want the component's own", d)
	}
}

// TestFromOperation_ResponseRefDescriptionOverride covers the same $ref
// sibling-description precedence for a response, e.g. "200": {"$ref":
// "#/components/responses/TimeEntryResponse", "description": "The stopped
// workspace TimeEntry."} -- reproduced from a real regression in the toggl
// fixture, where the component's own generic description ("Returns a time
// entry") was shown instead of the operation-specific override.
func TestFromOperation_ResponseRefDescriptionOverride(t *testing.T) {
	sharedResponse := &openapi.Response{Description: "Returns a time entry"}
	sharedResponse.Content = openapi.Content{}
	sharedResponse.Content.Set("application/json", &openapi.MediaType{Schema: makeNamedRef("TimeEntry")})

	withOverride := &openapi.ResponseRef{
		Value: sharedResponse,
		Ref: &openapi.Reference{
			Identifier:  "#/components/responses/TimeEntryResponse",
			Description: "The stopped workspace TimeEntry.",
		},
	}

	op := &openapi.Operation{OperationID: "stopTimeEntry"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", withOverride)

	got, err := ir.FromOperation("/time_entries/stop", nil, "POST", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if d := got.Responses[0].Description; d != "The stopped workspace TimeEntry." {
		t.Errorf("Description = %q, want the $ref's override", d)
	}

	if sharedResponse.Description != "Returns a time entry" {
		t.Errorf("shared component's own Description was overwritten: %q", sharedResponse.Description)
	}

	// A second operation referencing the same component without its own
	// override must still see the component's own description.
	withoutOverride := &openapi.ResponseRef{
		Value: sharedResponse,
		Ref:   &openapi.Reference{Identifier: "#/components/responses/TimeEntryResponse"},
	}

	op2 := &openapi.Operation{OperationID: "getTimeEntry"}
	op2.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op2.Responses.Set("200", withoutOverride)

	got2, err := ir.FromOperation("/time_entries/{id}", nil, "GET", op2, nil)
	if err != nil {
		t.Fatal(err)
	}

	if d := got2.Responses[0].Description; d != "Returns a time entry" {
		t.Errorf("Description = %q, want the component's own", d)
	}
}

func TestFromOperation_MissingOperationID(t *testing.T) {
	op := &openapi.Operation{}

	_, err := ir.FromOperation("/pets", nil, "GET", op, nil)
	if err == nil {
		t.Fatal("expected error for missing operationId")
	}
}

func TestFromOperation_PathItemParamsMerge(t *testing.T) {
	// Path-item param "limit", operation overrides with its own "limit"
	pathItemParams := openapi.ParameterList{
		makeParam("limit", openapi.ParameterLocationQuery, false, &openapi.Schema{Type: openapi.TypeInteger}),
		makeParam("offset", openapi.ParameterLocationQuery, false, &openapi.Schema{Type: openapi.TypeInteger}),
	}
	opParams := openapi.ParameterList{
		makeParam("limit", openapi.ParameterLocationQuery, true, &openapi.Schema{Type: openapi.TypeInteger}), // override
	}

	op := &openapi.Operation{
		OperationID: "listPets",
		Parameters:  opParams,
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "application/json", nil))

	got, err := ir.FromOperation("/pets", pathItemParams, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Should have: offset (from path-item) + limit (from operation, overriding path-item)
	if len(got.QueryParams) != 2 {
		t.Fatalf("QueryParams len = %d, want 2 (offset + limit)", len(got.QueryParams))
	}
	// offset comes first (from path-item), then limit (from operation)
	if got.QueryParams[0].JSONName != "offset" {
		t.Errorf("QueryParams[0].JSONName = %q, want offset", got.QueryParams[0].JSONName)
	}

	if got.QueryParams[1].JSONName != "limit" {
		t.Errorf("QueryParams[1].JSONName = %q, want limit", got.QueryParams[1].JSONName)
	}
	// The operation's limit should be required=true (override wins)
	if !got.QueryParams[1].Required {
		t.Error("overridden limit.Required = false, want true")
	}
}

func TestFromOperation_RequestBody(t *testing.T) {
	bodySchema := makeNamedRef("NewPet")
	mt := &openapi.MediaType{Schema: bodySchema}
	c := openapi.Content{}
	c.Set("application/json", mt)

	rb := &openapi.RequestBodyRef{}
	rb.Value = &openapi.RequestBody{Content: c, Required: true}

	op := &openapi.Operation{
		OperationID: "createPet",
		RequestBody: rb,
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("201", makeResponse("Created", "", nil))

	got, err := ir.FromOperation("/pets", nil, "POST", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.RequestBody == nil {
		t.Fatal("RequestBody = nil, want &ReqBody")
	}

	if got.RequestBody.TypeName != "NewPet" {
		t.Errorf("TypeName = %q, want NewPet", got.RequestBody.TypeName)
	}

	if !got.RequestBody.Required {
		t.Error("Required = false, want true")
	}

	if len(got.Responses) != 1 || got.Responses[0].GoConstant != "http.StatusCreated" {
		t.Errorf("Responses[0].GoConstant = %q, want http.StatusCreated", got.Responses[0].GoConstant)
	}
}

func TestStatusCodeToConst(t *testing.T) {
	tests := []struct {
		op   *openapi.Operation
		code openapi.StatusCode
		want string
	}{
		{want: "http.StatusOK"},
		{want: "http.StatusCreated"},
		{want: "http.StatusNoContent"},
		{want: "http.StatusBadRequest"},
		{want: "http.StatusUnauthorized"},
		{want: "http.StatusForbidden"},
		{want: "http.StatusNotFound"},
		{want: "http.StatusTooManyRequests"},
		{want: "http.StatusInternalServerError"},
		{want: "http.StatusNonAuthoritativeInfo"},
		{want: "http.StatusMultiStatus"},
		{want: "http.StatusTeapot"},
	}

	codes := []openapi.StatusCode{"200", "201", "204", "400", "401", "403", "404", "429", "500", "203", "207", "418"}
	for i, tc := range tests {
		op := &openapi.Operation{OperationID: "testOp"}
		op.Responses = openapi.OperationResponses{} //nolint:exhaustive
		op.Responses.Set(codes[i], makeResponse("desc", "", nil))

		got, err := ir.FromOperation("/test", nil, "GET", op, nil)
		if err != nil {
			t.Fatal(err)
		}

		if len(got.Responses) == 0 {
			t.Fatalf("no responses for code %s", codes[i])
		}

		if got.Responses[0].GoConstant != tc.want {
			t.Errorf("code %s: GoConstant = %q, want %q", codes[i], got.Responses[0].GoConstant, tc.want)
		}
	}
}

func TestFromOperation_ParamMissingSchema(t *testing.T) {
	p := &openapi.ParameterRef{}
	p.Value = &openapi.Parameter{Name: "id", In: openapi.ParameterLocationPath, Required: true, Schema: nil}
	op := &openapi.Operation{
		OperationID: "getItem",
		Parameters:  openapi.ParameterList{p},
	}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "", nil))

	_, err := ir.FromOperation("/items/{id}", nil, "GET", op, nil)
	if err == nil {
		t.Fatal("expected error for missing param schema")
	}
}

func TestFromOperation_RequestBodyNoSchema(t *testing.T) {
	// request body content has a media type but no schema
	mt := &openapi.MediaType{Schema: nil}
	c := openapi.Content{}
	c.Set("application/json", mt)

	rb := &openapi.RequestBodyRef{}
	rb.Value = &openapi.RequestBody{Content: c}

	op := &openapi.Operation{OperationID: "createItem", RequestBody: rb}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("201", makeResponse("Created", "", nil))

	got, err := ir.FromOperation("/items", nil, "POST", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got.RequestBody != nil {
		t.Errorf("RequestBody = %v, want nil (no schema)", got.RequestBody)
	}
}

func TestFromOperation_RangeStatusCode(t *testing.T) {
	op := &openapi.Operation{OperationID: "testOp"}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("2XX", makeResponse("OK", "", nil))

	got, err := ir.FromOperation("/test", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}
	// "2XX" is not a plain integer; statusCodeToConst falls back to string
	if len(got.Responses) == 0 {
		t.Fatal("no responses")
	}

	if got.Responses[0].StatusCode != "2XX" {
		t.Errorf("StatusCode = %q, want 2XX", got.Responses[0].StatusCode)
	}
}

func TestJSPathTemplate(t *testing.T) {
	tests := []struct {
		pathTemplate string
		pathParams   []ir.Param
		want         string
	}{
		{"/pets", nil, "/pets"},
		{"/pets/{petId}", []ir.Param{{JSONName: "petId", GoName: "petID"}}, "/pets/${petID}"},
		{"/accounts/{account_id}/positions", []ir.Param{{JSONName: "account_id", GoName: "accountID"}}, "/accounts/${accountID}/positions"},
		{"/api/xbrl/companyfacts/CIK{cik}.json", []ir.Param{{JSONName: "cik", GoName: "cik"}}, "/api/xbrl/companyfacts/CIK${cik}.json"},
	}
	for _, tc := range tests {
		op := ir.Operation{PathTemplate: tc.pathTemplate, PathParams: tc.pathParams}
		if got := op.JSPathTemplate(); got != tc.want {
			t.Errorf("JSPathTemplate(%q) = %q, want %q", tc.pathTemplate, got, tc.want)
		}
	}
}

func TestFromOperation_Deprecated(t *testing.T) {
	op := &openapi.Operation{OperationID: "oldOp", Deprecated: true}
	op.Responses = openapi.OperationResponses{} //nolint:exhaustive
	op.Responses.Set("200", makeResponse("OK", "", nil))

	got, err := ir.FromOperation("/old", nil, "GET", op, nil)
	if err != nil {
		t.Fatal(err)
	}

	if !got.Deprecated {
		t.Error("Deprecated = false, want true")
	}
}

func TestFormatAndNotZeroExprs(t *testing.T) {
	type test struct {
		typ         openapi.DataType
		format      openapi.Format
		wantFmt     string
		wantNotZero string
	}

	tests := []test{
		{openapi.TypeString, "", `params.Name`, `params.Name != ""`},
		{openapi.TypeString, openapi.FormatEmail, `string(params.Name)`, `params.Name != ""`},
		{openapi.TypeString, openapi.FormatUUID, `params.Name.String()`, `params.Name != uuid.Nil()`},
		{openapi.TypeString, openapi.FormatURI, `params.Name.String()`, `params.Name.Host != ""`},
		{openapi.TypeString, openapi.FormatDateTime, `params.Name.Format(time.RFC3339)`, `!params.Name.IsZero()`},
		{openapi.TypeInteger, openapi.FormatDateTime, `strconv.Itoa(int(params.Name.Unix()))`, `!params.Name.IsZero()`},
		{openapi.TypeString, openapi.FormatDate, `params.Name.String()`, `params.Name != (civil.Date{})`},
		{openapi.TypeString, openapi.FormatIPv4, `params.Name.String()`, `params.Name != nil`},
		{openapi.TypeBoolean, "", `strconv.FormatBool(*params.Name)`, `params.Name != nil`},
		{openapi.TypeInteger, "", `strconv.Itoa(*params.Name)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatInt32, `strconv.FormatInt(int64(*params.Name), 10)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatInt64, `strconv.FormatInt(*params.Name, 10)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatUint, `strconv.FormatUint(uint64(*params.Name), 10)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatUint32, `strconv.FormatUint(uint64(*params.Name), 10)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatUint64, `strconv.FormatUint(*params.Name, 10)`, `params.Name != nil`},
		{openapi.TypeInteger, openapi.FormatDuration, `strconv.FormatInt(int64(*params.Name/time.Second), 10)`, `params.Name != nil`},
		{openapi.TypeNumber, openapi.FormatFloat, `strconv.FormatFloat(float64(*params.Name), 'f', -1, 32)`, `params.Name != nil`},
		{openapi.TypeNumber, "", `strconv.FormatFloat(*params.Name, 'f', -1, 64)`, `params.Name != nil`},
	}

	for _, tc := range tests {
		schema := &openapi.Schema{Type: tc.typ, Format: tc.format}
		params := openapi.ParameterList{makeParam("name", openapi.ParameterLocationQuery, false, schema)}
		op := &openapi.Operation{OperationID: "testOp", Parameters: params}
		op.Responses = openapi.OperationResponses{} //nolint:exhaustive
		op.Responses.Set("200", makeResponse("OK", "", nil))

		got, err := ir.FromOperation("/test", nil, "GET", op, nil)
		if err != nil {
			t.Fatalf("type=%s format=%s: %v", tc.typ, tc.format, err)
		}

		if len(got.QueryParams) == 0 {
			t.Fatal("no query params")
		}

		p := got.QueryParams[0]
		if got := p.FormatExpr(); got != tc.wantFmt {
			t.Errorf("type=%s format=%s: FormatExpr = %q, want %q",
				tc.typ, tc.format, got, tc.wantFmt)
		}

		if got := p.NotZero(); got != tc.wantNotZero {
			t.Fatalf("type=%s format=%s: ZeroCheck = %q, want %q",
				tc.typ, tc.format, got, tc.wantNotZero)
		}
	}
}

// TestFromOperation_samePathAndQueryName checks that the path takes its own parameter where the query has one of the
// same name, as Trakt's calendars have a start_date in both, whichever is declared first.
func TestFromOperation_samePathAndQueryName(t *testing.T) {
	t.Parallel()

	str := &openapi.Schema{Type: openapi.TypeString}
	path := makeParam("day", openapi.ParameterLocationPath, true, str)
	query := makeParam("day", openapi.ParameterLocationQuery, false, str)

	for name, params := range map[string]openapi.ParameterList{
		"path first":  {path, query},
		"query first": {query, path},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			op := &openapi.Operation{OperationID: "listCalendar", Parameters: params}
			op.Responses = openapi.OperationResponses{} //nolint:exhaustive
			op.Responses.Set("200", makeResponse("OK", "application/json", makeNamedRef("Calendar")))

			got, err := ir.FromOperation("/calendars/{day}", nil, "GET", op, nil)
			if err != nil {
				t.Fatal(err)
			}

			if want := "escapePathSegment(day)"; len(got.JoinPathArgs) != 2 || got.JoinPathArgs[1] != want {
				t.Errorf("JoinPathArgs = %q, want the last to be %s", got.JoinPathArgs, want)
			}
		})
	}
}
