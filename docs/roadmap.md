# Roadmap

Work not yet done. An entry is deleted once it is.

## No pointers in types only ever decoded

A field is a pointer where its zero value must be told apart from leaving it
out, so that a client can send `false`, `0` or `{}`. A type that only responses
use is never sent, and decoding rarely needs to tell an absent field from its
zero value, so its fields could drop the pointer. That needs to know which types
a request body can reach; a type both use keeps its pointers.

## Constructors that fill in fixed fields

A request parameter that can take only one value is sent by the client
itself. A request body's field that can take only one value, its `const` or
the only value of its `enum`, is still the caller's to set, such as a
discriminator of a union that is not a tagged struct, which infers its own.
A constructor, or a method that fills in
every such field left at its zero value, would spare the caller that, for a
struct used in a request body, or in one. Filling them in inside the
operation method instead would override what the caller set.

`MinimalLiteral` would need the same: it sets a union's first variant but not
the fields that tell the variants apart, so its value of a type that holds a
union may not decode. The generated tests of strict and lenient decoding leave
out every response type that holds one until it does.

## Path and header parameter styles

Query parameters are written in every style OpenAPI defines. A path parameter
is still a single value, with no `label` or `matrix` style and no array or
object, and a header parameter likewise; the server does not read header
parameters at all, so a service sees them empty.

## Server routes for a parameter inside a segment

A path parameter can share its segment with fixed text, as go-api-libs/ibkr's
`/portfolio/U{u}/summary` and sec's `/api/xbrl/companyfacts/CIK{cik}.json` do.
The client builds such a path, but `RegisterService` hands the template to
`http.ServeMux` as it is, and a wildcard there must be the whole segment, so
registering the service panics. The server would route the whole segment and
strip the fixed text itself, answering 404 where it is missing.

## More of oapi-codegen's extensions

`x-go-name` and `x-enum-varnames` / `x-enumNames` work as in
[oapi-codegen](https://github.com/oapi-codegen/oapi-codegen/blob/main/docs/extensions.md),
a property's own extensions beside a `$ref` winning over the referenced
schema's; `x-go-name` names parameters too. These would fit too, each as
oapi-codegen has it, once a spec needs
it:

- **`x-go-type` / `x-go-type-import`:** a field's or a type's Go type, given,
  such as a decimal type for a number written as a string.
- **`x-go-type-skip-optional-pointer`:** an optional field without a pointer,
  where its zero value needs no telling apart from its absence; see also "No
  pointers in types only ever decoded".
- **`x-omitzero`:** `omitzero` on a field that would not otherwise have it.
- **`x-oapi-codegen-extra-tags`:** more struct tags on a field.
- **`x-deprecated-reason`:** a `Deprecated:` paragraph in a type's or field's
  doc comment.
- **`x-order`:** a field's place in its struct, where the spec's order of
  properties is not the one wanted.

The others do not fit: `x-omitempty` is `x-omitzero`'s older form,
`x-go-type-name` a second way to name a type beside `x-go-name`,
`x-go-json-ignore` a property better left out of the spec,
`x-oapi-codegen-only-honour-go-name` an unexported field, and
`x-oapi-codegen-enum-merge` a choice between ways of merging one property's
enums across an `allOf`'s parts, which the generator does not merge.

## Unknown enum values outside debug mode

A value an `enum` does not list decodes into its type as any other string or
number would, and only debug mode records it. That leaves the one place where
decoding is lenient without being asked to be: strict decoding could fail on it
as it does on an unknown member, and lenient decoding accept it, so that an API
adding a value shows itself the same way an API adding a member does.

## Retries and rate limiting: parked

A generated client does not retry or pace its requests: a call fails fast, and
what to do about a failure is the caller's. `api.RetryAfter` and `api.NotSent`
in go-api-libs/api tell a caller what the API and the network said, and debug
mode records a 429 or 503 the specification does not list, which shows how
often one happens.

Should that show retries are needed, the logic would go in one hand-written
package in go-api-libs/api, not in generated code, fed by facts about each API
from its specification: which operations are safe to repeat, as an
`x-idempotent` on a POST that only reads, and which responses mean "try
again", as an `x-retry` on Notion's 409 `conflict_error`. The caller's
context deadline would be the only limit on how long to try. Pacing would
follow the API's own `Retry-After` and remaining-quota headers rather than a
limit of the client's, which one process cannot hold for several.

## Parameter names that are no Go identifier

A parameter named with brackets, as GetResponse's `query[email]`, becomes
`Query [email]` in Go, which does not compile. go-api-libs/getresponse names it
with an `x-go-name` for now; the name could be made an identifier, as
`QueryEmail`, as schema names are.

## Every key of a security requirement required

Of several `apiKey` schemes, only the one every requirement lists is required;
the others are optional keys. A requirement that lists two, as Geniuslink's
`X-Api-Key` and `X-Api-Secret`, needs both, so `NewClient` should fail without
either, where it now fails only without the first by name.
