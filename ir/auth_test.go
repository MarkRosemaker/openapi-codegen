package ir_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/MarkRosemaker/openapi-codegen/ir"
)

func TestFromDocument_AuthPerOperation(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "Pets", "version": "1"},
  "security": [{"bearerAuth": []}],
  "paths": {
    "/pets": {"get": {"operationId": "listPets", "responses": {"204": {"description": "ok"}}}},
    "/token": {"post": {"operationId": "createToken", "security": [{"basicAuth": []}], "responses": {"204": {"description": "ok"}}}},
    "/health": {"get": {"operationId": "health", "security": [], "responses": {"204": {"description": "ok"}}}},
    "/feed": {"get": {"operationId": "getFeed", "security": [{}, {"bearerAuth": []}], "responses": {"204": {"description": "ok"}}}}
  },
  "components": {
    "securitySchemes": {
      "basicAuth": {"type": "http", "scheme": "basic"},
      "bearerAuth": {"type": "http", "scheme": "bearer"}
    }
  }
}`))
	if err != nil {
		t.Fatal(err)
	}

	irDoc, err := ir.FromDocument(doc, "pets", "", false, false)
	if err != nil {
		t.Fatal(err)
	}

	if irDoc.Auth.Default != ir.AuthBearer {
		t.Errorf("default auth is %q, want bearer", irDoc.Auth.Default)
	}

	want := map[string]ir.AuthScheme{"ListPets": ir.AuthBearer, "CreateToken": ir.AuthBasic, "Health": "", "GetFeed": ir.AuthBearer}
	for _, op := range irDoc.Operations {
		if op.Auth != want[op.Name] {
			t.Errorf("%s sends %q, want %q", op.Name, op.Auth, want[op.Name])
		}

		// optional credentials are sent all the same, and only GetFeed's are optional
		if op.AuthOptional != (op.Name == "GetFeed") {
			t.Errorf("%s: credentials optional is %v", op.Name, op.AuthOptional)
		}
	}
}

// TestFromDocument_APIKey reads an apiKey security scheme, in a header, a query parameter or a cookie, as the key the
// client sends there on each operation that requires it, read from the environment variable named after the API.
// Where a spec also has an X-Api-Key header parameter, the scheme wins: a client has one API key.
func TestFromDocument_APIKey(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"header", "query", "cookie"} {
		t.Run(in, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "Finnhub API", "version": "1"},
  "security": [{"api_key": []}],
  "paths": {
    "/quote": {"get": {"operationId": "quote", "parameters": [{"name": "X-Api-Key", "in": "header", "required": true, "schema": {"type": "string"}}], "responses": {"204": {"description": "ok"}}}},
    "/health": {"get": {"operationId": "health", "security": [], "responses": {"204": {"description": "ok"}}}}
  },
  "components": {"securitySchemes": {"api_key": {"type": "apiKey", "in": "` + in + `", "name": "X-Finnhub-Token"}}}
}`))
			if err != nil {
				t.Fatal(err)
			}

			irDoc, err := ir.FromDocument(doc, "finnhub", "", false, false)
			if err != nil {
				t.Fatal(err)
			}

			if want := (ir.APIKey{In: in, Name: "X-Finnhub-Token", EnvName: "FINNHUB_API_KEY"}); irDoc.Auth.APIKey != want {
				t.Errorf("API key is %+v, want %+v", irDoc.Auth.APIKey, want)
			}

			if irDoc.Auth.Default != ir.AuthAPIKey {
				t.Errorf("default auth is %q, want apiKey", irDoc.Auth.Default)
			}

			for _, op := range irDoc.Operations {
				if want := map[string]ir.AuthScheme{"Quote": ir.AuthAPIKey}[op.Name]; op.Auth != want {
					t.Errorf("%s sends %q, want %q", op.Name, op.Auth, want)
				}
			}

			if p := irDoc.APIKey(); p != nil {
				t.Errorf("the X-Api-Key parameter is an API key too: %+v", p)
			}
		})
	}
}

// TestFromDocument_otherAPIKeys reads, of two apiKey schemes, one every security requirement lists as the API key,
// though the other's name sorts first, and the other as a key of its own: optional where a requirement leaves it out,
// required where every requirement lists it too. Requirements are alternatives; a requirement needs all it lists.
func TestFromDocument_otherAPIKeys(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		security string
		required bool
	}{
		"optional": {`[{"token": [], "aSession": []}, {"token": []}]`, false},
		"required": {`[{"token": [], "aSession": []}]`, true},
		// the empty requirement only makes credentials optional
		"required beside none": {`[{}, {"token": [], "aSession": []}]`, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "Problems", "version": "1"},
  "security": ` + tc.security + `,
  "paths": {"/problems": {"get": {"operationId": "listProblems", "responses": {"204": {"description": "ok"}}}}},
  "components": {
    "securitySchemes": {
      "aSession": {"type": "apiKey", "in": "cookie", "name": "SESSION"},
      "token": {"type": "apiKey", "in": "header", "name": "X-Token"}
    }
  }
}`))
			if err != nil {
				t.Fatal(err)
			}

			irDoc, err := ir.FromDocument(doc, "problems", "", false, false)
			if err != nil {
				t.Fatal(err)
			}

			if !tc.required {
				if got := irDoc.Auth.APIKey; got.Name != "X-Token" || got.EnvName != "PROBLEMS_KEY" {
					t.Errorf("API key = %+v, want X-Token from PROBLEMS_KEY", got)
				}

				want := ir.APIKey{In: "cookie", Name: "SESSION", EnvName: "PROBLEMS_A_SESSION", Field: "aSession", Option: "WithASession"}
				if got := irDoc.Auth.Others; len(got) != 1 || got[0] != want {
					t.Errorf("other keys = %+v, want %+v", got, want)
				}

				return
			}

			// both are listed everywhere: the first by name is the API key, and the other required beside it
			if got := irDoc.Auth.APIKey; got.Name != "SESSION" {
				t.Errorf("API key = %+v, want SESSION", got)
			}

			want := ir.APIKey{In: "header", Name: "X-Token", EnvName: "PROBLEMS_TOKEN", Field: "token", Option: "WithToken", Required: true}
			if got := irDoc.Auth.Others; len(got) != 1 || got[0] != want {
				t.Errorf("other keys = %+v, want %+v", got, want)
			}
		})
	}
}

// TestFromDocument_besideKey reads what goes in the Authorization header beside an API key from the requirements that
// list both, though the other's name sorts first: needed where all of them do, and else sent where it is set.
func TestFromDocument_besideKey(t *testing.T) {
	t.Parallel()

	for security, want := range map[string]struct {
		auth, beside ir.AuthScheme
		required     bool
	}{
		`[{"key": []}]`: {auth: ir.AuthAPIKey},
		`[{"key": []}, {"key": [], "aBearer": []}]`:                  {auth: ir.AuthAPIKey, beside: ir.AuthBearer},
		`[{"key": [], "aBearer": []}]`:                               {auth: ir.AuthAPIKey, beside: ir.AuthBearer, required: true},
		`[{"key": [], "aBasic": []}]`:                                {auth: ir.AuthAPIKey, beside: ir.AuthBasic, required: true},
		`[{}, {"key": [], "aBearer": []}]`:                           {auth: ir.AuthAPIKey, beside: ir.AuthBearer},
		`[{"key": [], "aBearer": []}, {"other": [], "aBearer": []}]`: {auth: ir.AuthAPIKey, beside: ir.AuthBearer, required: true},
		// alternatives, of which the client sends the first
		`[{"key": []}, {"aBearer": []}]`: {auth: ir.AuthAPIKey},
		`[{"aBearer": []}, {"key": []}]`: {auth: ir.AuthBearer},
	} {
		t.Run(security, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "Movies", "version": "1"},
  "security": ` + security + `,
  "paths": {"/movies": {"get": {"operationId": "listMovies", "responses": {"204": {"description": "ok"}}}}},
  "components": {
    "securitySchemes": {
      "aBasic": {"type": "http", "scheme": "basic"},
      "aBearer": {"type": "http", "scheme": "bearer"},
      "key": {"type": "apiKey", "in": "header", "name": "X-Key"},
      "other": {"type": "apiKey", "in": "query", "name": "key"}
    }
  }
}`))
			if err != nil {
				t.Fatal(err)
			}

			irDoc, err := ir.FromDocument(doc, "movies", "", false, false)
			if err != nil {
				t.Fatal(err)
			}

			op := irDoc.Operations[0]
			if op.Auth != want.auth || op.Beside != want.beside || op.BesideRequired != want.required {
				t.Errorf("sends %q beside %q, required %v, want %+v", op.Beside, op.Auth, op.BesideRequired, want)
			}

			// NewClient requires what every call does
			if required := irDoc.Auth.Beside != ""; required != want.required {
				t.Errorf("the client requires %q beside the key, want it required: %v", irDoc.Auth.Beside, want.required)
			}
		})
	}
}
