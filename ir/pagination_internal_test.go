package ir

import (
	"encoding/json/jsontext"
	"strings"
	"testing"
)

func TestReadPaginationExt(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ext     string
		want    paginationExt
		wantErr bool
	}{
		{"", paginationExt{}, false},
		{`{"x-other":1}`, paginationExt{}, false},
		{`{"x-pagination":false}`, paginationExt{set: true, off: true}, false},
		{`{"x-pagination":{"cursor":"after","items":"entries"}}`, paginationExt{set: true, Cursor: "after", Items: "entries"}, false},
		{`{"x-pagination":{"cursr":"after"}}`, paginationExt{}, true},
		{`{"x-pagination":{"link":true,"items":"entries"}}`, paginationExt{set: true, link: true, Items: "entries"}, false},
		{`{"x-pagination":{"link":true,"cursor":"after"}}`, paginationExt{}, true},
	} {
		got, err := readPaginationExt(jsontext.Value(tc.ext))
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("%s: got %+v, %v; want %+v, error %v", tc.ext, got, err, tc.want, tc.wantErr)
		}
	}
}

// listOp is an operation that takes a cursor of the type as a query parameter and answers with a list L, whose next
// cursor is a string.
func listOp(cursorType string, ext paginationExt) Operation {
	return Operation{
		Name:            "ListThings",
		ParamStructName: "ListThingsParams",
		QueryParams:     Params{{JSONName: "start_cursor", FieldName: "StartCursor", Type: cursorType}},
		SuccessReturn:   &GoType{Name: "L"},
		pagination:      ext,
	}
}

var listSchemas = []Schema{{Name: "L", Kind: SchemaKindStruct, Fields: []Field{
	{Name: "Results", JSONName: "results", Type: "[]Thing"},
	{Name: "NextCursor", JSONName: "next_cursor", Type: "string"},
	{Name: "HasMore", JSONName: "has_more", Type: "bool"},
}}}

func TestPaginate(t *testing.T) {
	t.Parallel()

	ops := []Operation{listOp("string", paginationExt{})}
	if err := paginate(ops, listSchemas, Auth{}); err != nil {
		t.Fatal(err)
	}

	p := ops[0].Pagination
	if p == nil {
		t.Fatal("a list of results, a next cursor and has_more is not paged through")
	}

	if want := (Pagination{
		CursorType: "string", NextField: "NextCursor", MoreField: "HasMore", ItemsField: "Results", ItemType: "Thing",
		Prepare: "var p ListThingsParams\nif params != nil {\np = *params\n}\np.StartCursor = cursor", Args: ", &p",
	}); *p != want {
		t.Errorf("got %+v\nwant %+v", *p, want)
	}

	// a cursor of another type than the list's is no cursor of the list, unless x-pagination says it is
	ops = []Operation{listOp("int", paginationExt{})}
	if err := paginate(ops, listSchemas, Auth{}); err != nil || ops[0].Pagination != nil {
		t.Errorf("a cursor of another type: got %+v, %v; want none", ops[0].Pagination, err)
	}

	ops = []Operation{listOp("int", paginationExt{set: true})}
	if err := paginate(ops, listSchemas, Auth{}); err == nil || !strings.Contains(err.Error(), "ListThings: x-pagination") {
		t.Errorf("x-pagination on a cursor of another type: got %v, want its error", err)
	}

	ops = []Operation{listOp("string", paginationExt{set: true, off: true})}
	if err := paginate(ops, listSchemas, Auth{}); err != nil || ops[0].Pagination != nil {
		t.Errorf("x-pagination false: got %+v, %v; want none", ops[0].Pagination, err)
	}

	// a named list of items is followed to its items
	named := []Schema{
		{Name: "L", Kind: SchemaKindStruct, Fields: []Field{
			{Name: "Things", JSONName: "things", Type: "Things"},
			{Name: "NextCursor", JSONName: "next_cursor", Type: "string"},
		}},
		{Name: "Things", Kind: SchemaKindAlias, Type: "[]Thing"},
	}

	ops = []Operation{listOp("string", paginationExt{set: true, Items: "things"})}
	if err := paginate(ops, named, Auth{}); err != nil || ops[0].Pagination == nil || ops[0].Pagination.ItemType != "Thing" {
		t.Errorf("a named list: got %+v, %v; want items of Thing", ops[0].Pagination, err)
	}

	ops = []Operation{listOp("string", paginationExt{}), {Name: "ListThingsAll"}}
	if err := paginate(ops, listSchemas, Auth{}); err != nil || ops[0].Pagination != nil {
		t.Errorf("a name taken: got %+v, %v; want none", ops[0].Pagination, err)
	}
}

// TestPaginate_Pointers pages through a list whose cursor is a number that may be null, by a parameter that may be 0.
func TestPaginate_Pointers(t *testing.T) {
	t.Parallel()

	op := listOp("int", paginationExt{})
	op.QueryParams[0].Pointer = true

	ops := []Operation{op}
	if err := paginate(ops, []Schema{{Name: "L", Kind: SchemaKindStruct, Fields: []Field{
		{Name: "Results", JSONName: "results", Type: "[]Thing"},
		{Name: "NextCursor", JSONName: "next_cursor", Type: "*int"},
		{Name: "HasMore", JSONName: "has_more", Type: "*bool"},
	}}}, Auth{}); err != nil || ops[0].Pagination == nil {
		t.Fatalf("got %+v, %v; want a list paged through", ops[0].Pagination, err)
	}

	p := *ops[0].Pagination

	// the first page's cursor, 0, is not sent
	if want := "if cursor != *new(int) {\np.StartCursor = &cursor\n}"; !strings.HasSuffix(p.Prepare, want) {
		t.Errorf("Prepare = %q, want it to end in %q", p.Prepare, want)
	}

	stop := "if l.NextCursor == nil {\nreturn *new(int), false\n}\n\n"
	if got, want := p.Next(), stop+"return *l.NextCursor, l.HasMore != nil && *l.HasMore"; got != want {
		t.Errorf("Next = %q, want %q", got, want)
	}

	p.MoreField, p.MorePointer = "", false
	if got, want := p.Next(), stop+"return *l.NextCursor, *l.NextCursor != *new(int)"; got != want {
		t.Errorf("Next = %q, want %q", got, want)
	}
}

func TestPaginate_link(t *testing.T) {
	schemas := []Schema{
		{Name: "Thing"},
		{Name: "Runs", Fields: []Field{{Name: "Total", JSONName: "total", Type: "int"}, {Name: "WorkflowRuns", JSONName: "workflow_runs", Type: "[]Thing"}}},
		{Name: "Diff", Fields: []Field{{Name: "Files", JSONName: "files", Type: "[]Thing"}, {Name: "Commits", JSONName: "commits", Type: "[]Thing"}}},
	}

	for name, tc := range map[string]struct {
		success, method string
		header          bool
		ext             paginationExt
		want            *Pagination
		wantErr         bool
		keyIn           string
	}{
		"the only list of an object": {"Runs", "GET", true, paginationExt{}, &Pagination{Link: true, ItemsField: "WorkflowRuns", ItemType: "Thing"}, false, ""},
		"no header":                  {"Runs", "GET", false, paginationExt{}, nil, false, ""},
		"said by x-pagination":       {"Runs", "GET", false, paginationExt{set: true, link: true}, &Pagination{Link: true, ItemsField: "WorkflowRuns", ItemType: "Thing"}, false, ""},
		"turned off":                 {"Runs", "GET", true, paginationExt{set: true, off: true}, nil, false, ""},
		"one of two lists":           {"Diff", "GET", true, paginationExt{set: true, link: true, Items: "commits"}, &Pagination{Link: true, ItemsField: "Commits", ItemType: "Thing"}, false, ""},
		"which of two lists":         {"Diff", "GET", true, paginationExt{}, nil, false, ""},
		"no list, but said":          {"Thing", "GET", false, paginationExt{set: true, link: true}, nil, true, ""},
		"a key in the header":        {"Runs", "GET", true, paginationExt{}, &Pagination{Link: true, ItemsField: "WorkflowRuns", ItemType: "Thing"}, false, "header"},
		"a key in the query":         {"Runs", "GET", true, paginationExt{}, nil, false, "query"},
		"the same, but said":         {"Runs", "GET", true, paginationExt{set: true, link: true}, nil, true, "query"},
		"no GET":                     {"Runs", "POST", true, paginationExt{}, nil, false, ""},
	} {
		ops := []Operation{{Name: "ListRuns", Method: tc.method, SuccessReturn: &GoType{Name: tc.success}, linkHeader: tc.header, pagination: tc.ext}}

		var auth Auth
		if tc.keyIn != "" {
			ops[0].Auth, auth.APIKey = AuthAPIKey, APIKey{In: tc.keyIn, Name: "key"}
		}

		if err := paginate(ops, schemas, auth); (err != nil) != tc.wantErr {
			t.Errorf("%s: got %v", name, err)
		}

		if got := ops[0].Pagination; (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: got %+v, want %+v", name, got, tc.want)
		}
	}
}
