```bash
go get -tool github.com/MarkRosemaker/openapi-codegen/cmd/openapi-codegen
```

Then have `go generate` run it, from any Go file at the module's root:

```go
//go:generate go tool openapi-codegen -spec openapi.json -out ./gen -pkg mypkg -client
```

At least one of `-client`, `-server`, or `-js` is required. Types are generated
automatically whenever a client or server is, with `types.gen_test.go` where there is something to test in
them, such as an enum, and client tests whenever a client is.

| Flag | Default | Purpose |
|---|---|---|
| `-spec` | `api/openapi.json` | Path to the OpenAPI specification |
| `-out` | `pkg/<package>` | Output directory for generated files |
| `-pkg` | the repository's name, lower case, without dashes: the module path's last element where the working directory holds `go.mod`, otherwise the directory's name | Go package name, and the prefix of `api.js`'s events |
| `-agent` | — | `User-Agent` string for the generated client |
| `-client` | `false` | Generate `client.gen.go` and `client.gen_test.go` |
| `-server` | `false` | Generate `server.gen.go` |
| `-js` | `false` | Generate `api.js` |
| `-fake` | `false` | Generate a fake of the API for tests: `server.gen.go`, `fake.gen.go` and the package `<package>test` |
| `-debug` | `false` | Generate the client in debug mode, see [Debug mode](#features) |

It can also be used as a library:

```bash
go get github.com/MarkRosemaker/openapi-codegen
```

```go
import "github.com/MarkRosemaker/openapi-codegen"

err := codegen.Generate(codegen.Config{
    SpecPath:    "api/openapi.json",
    OutputDir:   "pkg/mypkg",
    PackageName: "mypkg",
})
```

`Config` accepts an already-parsed `*openapi.Document` instead of `SpecPath`, and an
`afero.Fs` instead of `OutputDir`, so generation can run entirely in memory.
