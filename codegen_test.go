package codegen_test

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/codegen/golden"
	"github.com/MarkRosemaker/openapi"
	codegen "github.com/MarkRosemaker/openapi-codegen"
	"github.com/MarkRosemaker/openapi-codegen/config"
	"github.com/MarkRosemaker/openapi-codegen/ir"
	"github.com/spf13/afero"
)

// Whether to test in debug mode.
const (
	debugMode  = false
	production = true
)

//go:embed testdata
var testdata embed.FS

var genAll = config.Generate{
	Types:      true,
	Client:     true,
	ClientTest: true,
	Server:     true,
	JS:         true,
	Fake:       true,
}

// TestCodegen_TestData generates each package in testdata from its specification and interactions, three times over,
// and must get the files there each time. golden holds every case the generator handles, once; auth, debug and
// noresponse are what golden cannot be as well: a document whose every request sends credentials, the one generated in
// debug mode, and one whose fake answers nothing with success. The files are edited by hand, never regenerated, so a
// change in what comes out is read before it is accepted. refusal is an API that refuses with a success status, which
// would make every golden success refusable. keytoken is an API whose every call takes an app's key, some a user's token
// beside it. lenient is a client in
// production of an API that changes without notice, and what a document chooses at its root for all of its operations.
func TestCodegen_TestData(t *testing.T) {
	entries, err := testdata.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range entries {
		t.Run(tc.Name(), func(t *testing.T) {
			name := tc.Name()

			f, err := testdata.Open(filepath.Join("testdata", name, "api", "openapi.json"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close() //nolint

			doc, err := openapi.LoadFromReader(f)
			if err != nil {
				t.Fatal(err)
			}

			debug := debugMode || slices.Contains([]string{"debug", "apikey", "lenient"}, name) // apikey and lenient check what debug mode records

			irDoc, err := ir.FromDocument(doc, name, "", production, debug)
			if err != nil {
				t.Fatalf("build IR: %v", err)
			}

			iasPath := filepath.Join("testdata", name, "api", "interactions.json")

			ias, err := cassette.InteractionsReadFile(iasPath)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}

			for it := range 3 {
				t.Run(fmt.Sprintf("iteration %d", it+1), func(t *testing.T) {
					memFs := afero.NewMemMapFs()

					golden.WriteJSON(t, memFs, "ir.json", irDoc)

					if err := codegen.Generate(codegen.Config{
						Debug:        debug,
						Spec:         doc,
						PackageName:  strings.ReplaceAll(name, "-", ""),
						ImportPath:   "github.com/MarkRosemaker/openapi-codegen/testdata/" + name + "/pkg/" + strings.ReplaceAll(name, "-", ""),
						OutputFs:     memFs,
						Interactions: ias,
						Generate:     genAll,
						Production:   production,
					}); err != nil {
						t.Fatal(err)
					}

					wantFs := afero.NewBasePathFs(afero.NewOsFs(), filepath.Join("testdata", name, "pkg", strings.ReplaceAll(name, "-", "")))
					golden.Compare(t, wantFs, memFs, golden.Skip(handWritten))
				})
			}
		})
	}
}

// handWritten reports whether path is a file a golden directory carries but
// the generator does not produce. An error response type is passed to
// api.NewErrCustom, which takes an error, so the package author writes its
// Error method; what a good message reads like depends on the API, so the
// generator does not guess. A test the generator did not write is one too.
func handWritten(path string) bool {
	switch base := filepath.Base(path); base {
	case "error.go", "errors.go":
		return true
	default:
		return strings.HasSuffix(base, "_test.go") && !strings.HasSuffix(base, ".gen_test.go")
	}
}
