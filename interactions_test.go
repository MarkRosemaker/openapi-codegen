package codegen

import (
	"encoding/json/v2"
	"net/url"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestMatchInteractions_ErrorsOnMethodMismatch(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{Name: "PostFoo", Method: "POST", PathTemplate: "/foo"},
		},
	}

	err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 200},
		},
	})
	if err == nil {
		t.Fatal("expected error for unmatched interaction")
	}
}

func TestMatchInteractions_ErrorsOnNoMatch(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{Name: "GetBar", Method: "GET", PathTemplate: "/bar"},
		},
	}

	err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 200},
		},
	})
	if err == nil {
		t.Fatal("expected error for unmatched interaction")
	}
}

func TestMatchInteractions_WithPathParam(t *testing.T) {
	doc := &ir.Document{
		BaseURL: ir.URLParts{Path: "/v1"},
		Operations: []ir.Operation{
			{
				Name:         "GetPet",
				Method:       "GET",
				PathTemplate: "/{id}",
				PathParams: []ir.Param{
					{GoName: "id", JSONName: "id", Type: "string"},
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://api.example.com/v1/abc-123")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	if len(doc.InteractionCalls[0].PathArgs) != 1 {
		t.Fatalf("expected 1 path arg, got %d", len(doc.InteractionCalls[0].PathArgs))
	}

	if doc.InteractionCalls[0].PathArgs[0] != `"abc-123"` {
		t.Errorf("unexpected path arg: %s", doc.InteractionCalls[0].PathArgs[0])
	}
}

func TestMatchInteractions_WithQueryParam(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{
				Name:            "ListItems",
				Method:          "GET",
				PathTemplate:    "/items",
				ParamStructName: "ListItemsParams",
				QueryParams: []ir.Param{
					{
						GoName:    "limit",
						FieldName: "Limit",
						JSONName:  "limit",
						Type:      "int",
					},
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/items?limit=10")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	if len(doc.InteractionCalls[0].QueryArgs) != 1 {
		t.Fatalf("expected 1 query arg, got %d", len(doc.InteractionCalls[0].QueryArgs))
	}

	if doc.InteractionCalls[0].QueryArgs[0].Literal != "10" {
		t.Errorf("unexpected query arg literal: %s", doc.InteractionCalls[0].QueryArgs[0].Literal)
	}
}

func TestMatchInteractions_EmptyBasePath(t *testing.T) {
	doc := &ir.Document{
		// BaseURL.Path is empty: base == root
		Operations: []ir.Operation{
			{Name: "GetFoo", Method: "GET", PathTemplate: "/foo"},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Errorf("expected 1 call, got %d", len(doc.InteractionCalls))
	}
}

func TestMatchPathTemplate(t *testing.T) {
	tests := []struct {
		tmpl  string
		path  string
		match bool
		key   string
		val   string
	}{
		{"/foo", "/foo", true, "", ""},
		{"/foo", "/bar", false, "", ""},
		{"/{id}", "/abc", true, "id", "abc"},
		{"/CIK{cik}.json", "/CIK0000320193.json", true, "cik", "0000320193"},
		{"/{id}/children", "/abc/children", true, "id", "abc"},
		{"/{id}/children", "/abc/grandchildren", false, "", ""},
		{"/a/b", "/a", false, "", ""},
		// trailing wildcard param consuming multiple slash-separated segments
		{"/package/{path}", "/package/github.com/google/go-cmp/cmp", true, "path", "github.com/google/go-cmp/cmp"},
		{"/package/{path}", "/package/single", true, "path", "single"},
		// a trailing slash in the spec, which the client's url.JoinPath drops
		{"/v7/finance/options/{ticker}/", "/v7/finance/options/ONDS", true, "ticker", "ONDS"},
		{"/v7/finance/options/{ticker}", "/v7/finance/options/ONDS/", true, "ticker", "ONDS"},
	}

	for _, tc := range tests {
		vals, ok, _ := matchPathTemplate(tc.tmpl, tc.path)
		if ok != tc.match {
			t.Errorf("matchPathTemplate(%q, %q): got match=%v, want %v", tc.tmpl, tc.path, ok, tc.match)
			continue
		}

		if tc.key != "" && vals[tc.key] != tc.val {
			t.Errorf("matchPathTemplate(%q, %q): param[%q]=%q, want %q",
				tc.tmpl, tc.path, tc.key, vals[tc.key], tc.val)
		}
	}
}

func TestMatchPathTemplate_ExactFlag(t *testing.T) {
	// Segment-for-segment matches are exact; wildcard captures are not.
	if _, ok, exact := matchPathTemplate("/tasks/{id}", "/tasks/abc"); !ok || !exact {
		t.Errorf("segment-count match: ok=%v exact=%v, want true", ok, exact)
	}

	if _, ok, exact := matchPathTemplate("/tasks/{id}", "/tasks/abc/score/up"); !ok || exact {
		t.Errorf("wildcard match: ok=%v exact=%v, want true false", ok, exact)
	}

	if _, ok, exact := matchPathTemplate("/tasks/{id}/score/up", "/tasks/abc/score/up"); !ok || !exact {
		t.Errorf("longer exact match: ok=%v exact=%v, want true", ok, exact)
	}
}

func TestMatchInteractions_PrefersExactOverWildcard(t *testing.T) {
	// Both operations match /tasks/abc/score/up: the shorter template wildcards
	// the trailing segments, but the longer template matches exactly. The
	// longer one must win regardless of declaration order.
	scoreUp := ir.Operation{
		Name:         "ListApiv3TaskScoreUp",
		Method:       "GET",
		PathTemplate: "/tasks/{taskId}/score/up",
		PathParams:   []ir.Param{{GoName: "taskID", JSONName: "taskId", Type: "string"}},
	}
	getTask := ir.Operation{
		Name:         "GetApiv3TaskByTaskID",
		Method:       "GET",
		PathTemplate: "/tasks/{taskId}",
		PathParams:   []ir.Param{{GoName: "taskID", JSONName: "taskId", Type: "string"}},
	}

	for _, order := range [][]ir.Operation{{getTask, scoreUp}, {scoreUp, getTask}} {
		doc := &ir.Document{Operations: order}
		if err := matchInteractions(doc, cassette.Interactions{
			{
				Request:  cassette.Request{Method: "GET", URL: parseURL("https://habitica.com/tasks/abc/score/up")},
				Response: cassette.Response{StatusCode: 200},
			},
		}); err != nil {
			t.Fatal(err)
		}

		if len(doc.InteractionCalls) != 1 {
			t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
		}

		if got := doc.InteractionCalls[0].Op.Name; got != "ListApiv3TaskScoreUp" {
			t.Errorf("order %v: matched %s, want ListApiv3TaskScoreUp", []string{order[0].Name, order[1].Name}, got)
		}

		if got := doc.InteractionCalls[0].PathArgs[0]; got != `"abc"` {
			t.Errorf("path arg = %s, want %q", got, `"abc"`)
		}
	}
}

func TestMatchInteractions_PrefersLiteralOverParam(t *testing.T) {
	// Both operations match /running exactly, one through a literal segment
	// and one through a parameter. The literal one must win regardless of
	// declaration order, or /running gets replayed as GetThing("running").
	getThing := ir.Operation{
		Name:         "GetThing",
		Method:       "GET",
		PathTemplate: "/{thingID}",
		PathParams:   []ir.Param{{GoName: "thingID", JSONName: "thingID", Type: "string"}},
	}
	listRunning := ir.Operation{
		Name:         "ListRunningThings",
		Method:       "GET",
		PathTemplate: "/running",
	}

	for _, order := range [][]ir.Operation{{getThing, listRunning}, {listRunning, getThing}} {
		doc := &ir.Document{Operations: order}
		if err := matchInteractions(doc, cassette.Interactions{
			{
				Request:  cassette.Request{Method: "GET", URL: parseURL("http://localhost:8083/running")},
				Response: cassette.Response{StatusCode: 200},
			},
		}); err != nil {
			t.Fatal(err)
		}

		if got := doc.InteractionCalls[0].Op.Name; got != "ListRunningThings" {
			t.Errorf("order %v: matched %s, want ListRunningThings", []string{order[0].Name, order[1].Name}, got)
		}
	}
}

func TestExtractSegmentParam_MidSegmentMismatch(t *testing.T) {
	out := map[string]string{}
	// Prefix mismatch
	if extractSegmentParam("CIK{id}.json", "WRONG0001.json", out) {
		t.Error("expected mismatch on prefix")
	}
	// Suffix mismatch
	if extractSegmentParam("CIK{id}.json", "CIK0001.xml", out) {
		t.Error("expected mismatch on suffix")
	}
	// The prefix and the suffix share the segment's only letter
	if extractSegmentParam("a{id}a", "a", out) {
		t.Error("expected mismatch on a segment too short for both")
	}
	// Both match
	if !extractSegmentParam("CIK{id}.json", "CIK0001.json", out) {
		t.Error("expected match")
	}
}

func TestGoLiteralForType(t *testing.T) {
	tests := []struct {
		param ir.Param
		value string
		want  string
	}{
		{ir.Param{Type: "string"}, "hello", `"hello"`},
		{ir.Param{Type: "int"}, "42", "42"},
		{ir.Param{Type: "int32"}, "10", "10"},
		{ir.Param{Type: "int64"}, "100", "100"},
		{ir.Param{Type: "uint"}, "5", "5"},
		{ir.Param{Type: "uint32"}, "3", "3"},
		{ir.Param{Type: "uint64"}, "7", "7"},
		{ir.Param{Type: "float32"}, "1.5", "1.5"},
		{ir.Param{Type: "float64"}, "1.5", "1.5"},
		{
			ir.Param{Type: "uuid.UUID"},
			"96245c8f-1784-44a4-82ad-1941127c3ec3",
			`uuid.MustParse("96245c8f-1784-44a4-82ad-1941127c3ec3")`,
		},
		// A date-time query/header/path param backed by an integer schema
		// (Unix seconds) must decode back to that same instant, not the
		// quoted digit string FormatExpr's encoding of it looks like.
		{ir.Param{Type: "time.Time", IsUnix: true}, "1790341107", "time.Unix(1790341107, 0)"},
		// A date-time string keeps its offset, so it formats back to what was recorded.
		{ir.Param{Type: "time.Time"}, "2024-01-15T10:30:00Z", "time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)"},
		{ir.Param{Type: "time.Time"}, "2024-01-15T10:30:00+02:00", `time.Date(2024, 1, 15, 10, 30, 0, 0, time.FixedZone("", 7200))`},
		// A date, such as Notion's Notion-Version header.
		{ir.Param{Type: "civil.Date"}, "2026-03-11", "civil.Date{Year: 2026, Month: 3, Day: 11}"},
		// A value that does not parse stays quoted, so the mismatch shows where it is.
		{ir.Param{Type: "civil.Date"}, "latest", `"latest"`},
	}
	for _, tc := range tests {
		got := goLiteralForType(tc.param, tc.value)
		if got != tc.want {
			t.Errorf("goLiteralForType(%+v, %q) = %q, want %q", tc.param, tc.value, got, tc.want)
		}
	}
}

func TestExtractSegmentParam_NoParam(t *testing.T) {
	out := map[string]string{}
	if !extractSegmentParam("foo", "foo", out) {
		t.Error("expected match for static segment")
	}

	if extractSegmentParam("foo", "bar", out) {
		t.Error("expected mismatch for static segment")
	}
}

func TestMatchInteractions_MidSegmentParam(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{
				Name:         "GetCompany",
				Method:       "GET",
				PathTemplate: "/api/xbrl/companyfacts/CIK{cik}.json",
				PathParams: []ir.Param{
					{GoName: "cik", JSONName: "cik", Type: "string"},
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request: cassette.Request{
				Method: "GET",
				URL:    parseURL("https://data.sec.gov/api/xbrl/companyfacts/CIK0000320193.json"),
			},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	if len(doc.InteractionCalls[0].PathArgs) != 1 {
		t.Fatalf("expected 1 path arg, got %d", len(doc.InteractionCalls[0].PathArgs))
	}

	want := `"0000320193"`
	if doc.InteractionCalls[0].PathArgs[0] != want {
		t.Errorf("path arg = %q, want %q", doc.InteractionCalls[0].PathArgs[0], want)
	}
}

func TestMatchInteractions_BasePathStripping(t *testing.T) {
	doc := &ir.Document{
		BaseURL: ir.URLParts{Path: "/v1/pets"},
		Operations: []ir.Operation{
			{Name: "ListPets", Method: "GET", PathTemplate: "/"},
			{
				Name:         "GetPet",
				Method:       "GET",
				PathTemplate: "/{petId}",
				PathParams:   []ir.Param{{GoName: "petID", JSONName: "petId", Type: "string"}},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("https://api.petstoreapi.com/v1/pets")},
			Response: cassette.Response{StatusCode: 200},
		},
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("https://api.petstoreapi.com/v1/pets/abc-123")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 2 {
		t.Fatalf("expected 2 calls, got %d", len(doc.InteractionCalls))
	}

	if doc.InteractionCalls[0].Op.Name != "ListPets" {
		t.Errorf("expected ListPets, got %s", doc.InteractionCalls[0].Op.Name)
	}

	if doc.InteractionCalls[1].Op.Name != "GetPet" {
		t.Errorf("expected GetPet, got %s", doc.InteractionCalls[1].Op.Name)
	}

	if !strings.Contains(doc.InteractionCalls[1].PathArgs[0], "abc-123") {
		t.Errorf("expected abc-123 in path arg, got %s", doc.InteractionCalls[1].PathArgs[0])
	}
}

// TestMatchInteractions_OwnServer: an operation with a server of its own is matched below that server's path.
func TestMatchInteractions_OwnServer(t *testing.T) {
	doc := &ir.Document{
		BaseURL: ir.URLParts{Path: "/v1"},
		Operations: []ir.Operation{
			{Name: "GetFile", Method: "GET", PathTemplate: "/pets", BaseURL: &ir.URLParts{Path: "/files"}},
			{Name: "ListPets", Method: "GET", PathTemplate: "/pets"},
		},
	}

	for path, want := range map[string]string{"/files/pets": "GetFile", "/v1/pets": "ListPets"} {
		if op, _ := pickOperation(doc.Operations, "GET", path, doc.BaseURL.Path, nil); op == nil || op.Name != want {
			t.Errorf("%s matched %v, want %s", path, op, want)
		}
	}

	// /v1beta only begins with the same letters as /v1
	doc.Operations = append(doc.Operations, ir.Operation{Name: "Beta", Method: "GET", PathTemplate: "/beta/pets"})
	if op, _ := pickOperation(doc.Operations, "GET", "/v1beta/pets", doc.BaseURL.Path, nil); op != nil {
		t.Errorf("/v1beta/pets matched %s", op.Name)
	}
}

// TestMatchInteractions_OtherServer: a call recorded against a server the document lists after the first is matched
// below that server's path, and made on a client of its own, one for each such server whatever else it is asked.
func TestMatchInteractions_OtherServer(t *testing.T) {
	mirror := ir.URLParts{Scheme: "https", Host: "mirror.example.org", Path: "/imitation/v2"}
	doc := &ir.Document{
		BaseURL: ir.URLParts{Scheme: "https", Host: "api.example.com", Path: "/v1"},
		OtherServers: []ir.URLParts{
			mirror,
			{Scheme: "https", Host: "mirror.example.org", Path: "/imitation/v2/deeper"},
			{Scheme: "https", Host: "api.example.com", Path: "/v1/staging"},
		},
		Operations: []ir.Operation{{Name: "ListPets", Method: "GET", PathTemplate: "/pets"}},
	}

	var ias cassette.Interactions
	for _, at := range []string{
		"https://api.example.com/v1/pets",                     // the first server
		"https://mirror.example.org/imitation/v2/pets",        // another
		"https://mirror.example.org/imitation/v2/deeper/pets", // a third, of the same host: the longer path is its own
		"https://api.example.com/v1/staging/pets",             // a fourth, below the first's own path
		"https://mirror.example.org/imitation/v2/pets",        // the second again: one client
		"https://stand-in.example.net/v1/pets",                // none listed: taken for the first
	} {
		ias = append(ias, &cassette.Interaction{
			Request:  cassette.Request{Method: "GET", URL: parseURL(at)},
			Response: cassette.Response{StatusCode: 200},
		})
	}

	if err := matchInteractions(doc, ias); err != nil {
		t.Fatal(err)
	}

	var clients []string
	for _, call := range doc.InteractionCalls {
		clients = append(clients, call.Client)
	}

	want := []string{"c", "atMirrorExampleOrg", "atMirrorExampleOrg2", "atApiExampleCom", "atMirrorExampleOrg", "c"}
	if strings.Join(clients, " ") != strings.Join(want, " ") {
		t.Errorf("clients: got %v, want %v", clients, want)
	}

	if len(doc.InteractionClients) != 3 || *doc.InteractionClients[0].Server != mirror {
		t.Errorf("clients declared: %+v", doc.InteractionClients)
	}

	// /imitation/v2beta only begins with the same letters as /imitation/v2
	err := matchInteractions(doc, cassette.Interactions{{
		Request:  cassette.Request{Method: "GET", URL: parseURL("https://mirror.example.org/imitation/v2beta/pets")},
		Response: cassette.Response{StatusCode: 200},
	}})
	if err == nil {
		t.Error("a call below no server's path was matched")
	}
}

func TestMatchInteractions_SuccessStatusCode(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{
				Name:         "GetFoo",
				Method:       "GET",
				PathTemplate: "/foo",
				Responses: ir.Responses{
					{StatusCode: "200", IsSuccess: true, GoType: &ir.GoType{Name: "Foo"}},
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	call := doc.InteractionCalls[0]
	if !call.IsSuccess {
		t.Error("IsSuccess = false, want true")
	}

	if call.ErrorType != "" {
		t.Errorf("ErrorType = %q, want empty", call.ErrorType)
	}
}

func TestMatchInteractions_ErrorStatusCodeWithSchema(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{
				Name:         "PostFoo",
				Method:       "POST",
				PathTemplate: "/foo",
				Responses: ir.Responses{
					{StatusCode: "200", IsSuccess: true, GoType: &ir.GoType{Name: "Foo"}},
					{StatusCode: "404", GoType: &ir.GoType{Name: "FooNotFoundResponse"}},
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "POST", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 404},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	call := doc.InteractionCalls[0]
	if call.IsSuccess {
		t.Error("IsSuccess = true, want false")
	}

	if call.ErrorType != "FooNotFoundResponse" {
		t.Errorf("ErrorType = %q, want FooNotFoundResponse", call.ErrorType)
	}
}

func TestMatchInteractions_ErrorStatusCodeWithoutSchema(t *testing.T) {
	doc := &ir.Document{
		Operations: []ir.Operation{
			{
				Name:         "PostFoo",
				Method:       "POST",
				PathTemplate: "/foo",
				Responses: ir.Responses{
					{StatusCode: "200", IsSuccess: true, GoType: &ir.GoType{Name: "Foo"}},
					{StatusCode: "403"}, // declared but no schema
				},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "POST", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 403},
		},
	}); err != nil {
		t.Fatal(err)
	}

	call := doc.InteractionCalls[0]
	if call.IsSuccess {
		t.Error("IsSuccess = true, want false")
	}

	if call.ErrorType != "" {
		t.Errorf("ErrorType = %q, want empty", call.ErrorType)
	}
}

func TestMatchInteractions_UndeclaredStatusCodeFallback(t *testing.T) {
	// No Responses declared at all: fall back to the HTTP convention.
	doc := &ir.Document{
		Operations: []ir.Operation{
			{Name: "GetFoo", Method: "GET", PathTemplate: "/foo"},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("http://example.com/foo")},
			Response: cassette.Response{StatusCode: 500},
		},
	}); err != nil {
		t.Fatal(err)
	}

	call := doc.InteractionCalls[0]
	if call.IsSuccess {
		t.Error("IsSuccess = true, want false for 500 fallback")
	}

	if call.ErrorType != "" {
		t.Errorf("ErrorType = %q, want empty", call.ErrorType)
	}
}

func TestFindResponse(t *testing.T) {
	op := &ir.Operation{
		Responses: ir.Responses{
			{StatusCode: "200", IsSuccess: true},
			{StatusCode: "404"},
		},
	}
	if r := findResponse(op, 200); r == nil || !r.IsSuccess {
		t.Errorf("findResponse(200) = %v, want success response", r)
	}

	if r := findResponse(op, 404); r == nil || r.IsSuccess {
		t.Errorf("findResponse(404) = %v, want non-success response", r)
	}

	if r := findResponse(op, 500); r != nil {
		t.Errorf("findResponse(500) = %v, want nil", r)
	}
}

func TestMatchInteractions_MultiSegmentPathParam(t *testing.T) {
	doc := &ir.Document{
		BaseURL: ir.URLParts{Path: "/v1beta"},
		Operations: []ir.Operation{
			{
				Name:         "GetPackage",
				Method:       "GET",
				PathTemplate: "/package/{path}",
				PathParams:   []ir.Param{{GoName: "path", JSONName: "path", Type: "string"}},
			},
		},
	}
	if err := matchInteractions(doc, cassette.Interactions{
		{
			Request:  cassette.Request{Method: "GET", URL: parseURL("https://pkg.go.dev/v1beta/package/github.com/google/go-cmp/cmp")},
			Response: cassette.Response{StatusCode: 200},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(doc.InteractionCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(doc.InteractionCalls))
	}

	want := `"github.com/google/go-cmp/cmp"`
	if doc.InteractionCalls[0].PathArgs[0] != want {
		t.Errorf("path arg = %q, want %q", doc.InteractionCalls[0].PathArgs[0], want)
	}
}

// parseURL is the URL s, which must parse.
func parseURL(s string) url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}

	return *u
}

// TestBodyLiteral checks that a recorded body becomes the Go value a person would write in the generated test.
func TestBodyLiteral(t *testing.T) {
	spec, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {},
  "components": {
    "schemas": {
      "Level": {"type": "integer", "enum": [1, 2, 3]},
      "Ratio": {"type": "number", "enum": [0.5, 1.25]},
      "Flag": {"type": "boolean", "enum": [true]},
      "Color": {"type": "string", "enum": ["dark red"]},
      "Score": {"type": "number"},
      "Tags": {"type": "object", "additionalProperties": {"type": "string"}},
      "Pet": {
        "type": "object",
        "required": ["name"],
        "properties": {
          "name": {"type": "string"},
          "level": {"$ref": "#/components/schemas/Level"},
          "nickname": {"type": "string"}
        }
      },
      "Post": {
        "type": "object",
        "properties": {
          "posted": {"type": "string", "format": "date-time-s"},
          "edited": {"type": "array", "items": {"type": "string", "format": "date-time-ms"}},
          "seen": {"type": "integer", "format": "date-time-ms"}
        }
      }
    }
  }
}`))
	if err != nil {
		t.Fatal(err)
	}

	doc, err := ir.FromDocument(spec, "t", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		goType string
		value  string // as JSON
		want   string
	}{
		{"Level", `2`, "LevelTwo"},
		{"Ratio", `1.25`, "RatioOneDot25"},
		{"Ratio", `0.5`, "RatioZeroDot5"},
		{"Flag", `true`, "FlagTrue"},
		{"Color", `"dark red"`, "ColorDarkRed"},
		// a value the enum does not declare is decoded at test time, so the test shows the mismatch
		{"Level", `7`, `apitest.MustDecode[Level](t, "7", jsonOpts)`},
		{"Color", `3`, `apitest.MustDecode[Color](t, "3", jsonOpts)`},
		{"Score", `9.5`, "Score(9.5)"},
		{"Tags", `{"a":"b"}`, `apitest.MustDecode[Tags](t, "{\"a\":\"b\"}", jsonOpts)`},
		{"Pet", `{"name":"Rex","level":3}`, "Pet{\nName: \"Rex\",\nLevel: LevelThree,\n}"},
		{"Pet", `{}`, "Pet{}"},
		{"*Pet", `null`, "nil"},
		{"*int", `4`, "new(4)"},
		// new(3) would be an *int: a constant that does not default to the pointer's type is converted to it
		{"*float64", `3`, "new(3.0)"},
		{"*float32", `3`, "new(float32(3))"},
		{"*float64", `2.5`, "new(2.5)"},
		{"*Score", `9.5`, "new(Score(9.5))"},
		{"[]Level", `[1,3]`, "[]Level{LevelOne, LevelThree}"},
		{"[]string", `"x"`, `apitest.MustDecode[[]string](t, "\"x\"", jsonOpts)`},
		{"bool", `false`, "false"},
		// unix time, as an integer or as a string of one, is the time it holds
		{
			"Post", `{"posted":"1795464914","edited":["1795464914123"],"seen":1795464914123}`,
			"Post{\nPosted: time.Date(2026, 11, 23, 20, 15, 14, 0, time.UTC),\n" +
				"Edited: []time.Time{time.Date(2026, 11, 23, 20, 15, 14, 123000000, time.UTC)},\n" +
				"Seen: time.Date(2026, 11, 23, 20, 15, 14, 123000000, time.UTC),\n}",
		},
	} {
		var v any
		if err := json.Unmarshal([]byte(tc.value), &v); err != nil {
			t.Fatal(err)
		}

		if got := bodyLiteral(doc, tc.goType, v); got != tc.want {
			t.Errorf("bodyLiteral(%s, %s) = %q, want %q", tc.goType, tc.value, got, tc.want)
		}
	}
}

func TestFallbackJSON_Deterministic(t *testing.T) {
	v := map[string]any{"property": "Blch", "date": map[string]any{"equals": "today", "after": "x"}, "and": []any{1.0}}

	want := `"{\"and\":[1],\"date\":{\"after\":\"x\",\"equals\":\"today\"},\"property\":\"Blch\"}"`
	for range 20 {
		if got := fallbackJSON(v); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
}
