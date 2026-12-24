---
tagline: From API spec to Go code you'd have written yourself.
logo:
    alt: A gopher cranking a machine that turns a rolled-up scroll into a stack of printed pages
    source: openapi-codegen.jpg
    width: 500
---

`openapi-codegen` parses an [OpenAPI 3.x](https://spec.openapis.org/oas/v3.1.0)
specification and generates idiomatic Go code — types, an HTTP client, an HTTP
server scaffold, and tests. An operation `getPet` at `/pets/{petId}` is a method
you call like any other:

```go
c, err := petstore.NewClient()
if err != nil {
    log.Fatal(err)
}

pet, err := c.GetPet(ctx, 7) // a *petstore.Pet
```
