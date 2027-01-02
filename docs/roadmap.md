# Roadmap

Work not yet done. An entry is deleted once it is.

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
object, and a header parameter likewise.

## Paging by link with a key in the query

An operation that sends its API key in the query gets no iterators by `Link`
header: the link may hold the key too, so following it as it is would send the
key twice, or one the link gave. Taking it out of the link first would do. No
library needs it yet.

## Parts of a specification passed over in silence

Each of these generates code that does not do what the specification says,
without an error:

- **A map's values that may be null** read as their zero value: a number's null
  is a 0, where a field or a list's item is a pointer.
- **Request bodies that are neither JSON nor `multipart/form-data`**, such as
  `application/x-www-form-urlencoded` or a `text/plain` whose schema is not
  `binary`, are sent as JSON under the media type declared.
- **Several kinds of text in one answer**, as GitHub's file contents come as
  JSON, `application/vnd.github.raw+json`, which is the file itself, a diff or a
  patch. An answer holds one text at most, a media type that is neither JSON,
  XML nor text is left out of it, and one that ends in `+json` is decoded as
  JSON, into a field no caller can reach where its schema is a string. Each
  wants a field of its own, as it came; an `Accept` parameter chooses between
  them already.
- **Cookie parameters** are left out, required ones too. Only an `apiKey`
  scheme's cookie is sent.
- **Security schemes of type `oauth2`, `openIdConnect` and `mutualTLS`** are
  ignored: the client sends no credential. A bearer token given by the caller
  would do for the first two.
- **A path item's or an operation's own server** is used by the Go client but
  not by `api.js`.

Until one is supported, failing the generation would at least say so.

## Names that collide

Two operations whose IDs differ only in how they are written, as `get-a` and
`getA`, two parameters of an operation with one name, as `page` in the query
and in a header, and a schema named after a type the generated code declares,
as `Client`, generate code that does not compile. Fields and enum members are
numbered already, a schema named `Service` names the server's interface
`Server` instead, and a schema can be renamed with `x-go-name`. The generator
could say which names collide.

## Names that say something else

Two components written alike are merged into one type, named after either, so
the body of a comment's update may be an `UpdateReview`. Two components with
names of their own could stay two types, which would rename and add types in
the libraries there are. Until then, an `x-go-name` on each keeps them apart.

`x-go-name` on a component also names every field that refers to it: with
`simple-user` named `User`, the member `author` is the field `User`. It should
name the type alone. Until then, an `x-go-name` beside the `$ref` names the
field.

## Large integers in recorded request bodies

The generated replay test writes a recorded request body as a Go literal,
read as a `float64`, so an integer beyond 2^53, such as `9007199254740993`,
comes out as another number, and the test fails.

## Server URLs with variables

`https://{region}.example.com` fails generation, as a host name cannot hold a
brace. The variables' defaults could be filled in.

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
  where its zero value needs no telling apart from its absence. A type that is
  only ever decoded has none already.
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

## Open enums

A client fails on a request body holding a value its `enum` does not list. An
API that documents its enum as open, taking values beyond those it lists, could
say so, as with Zalando's `x-extensible-enum`, so that such a value is sent.
Waiting for a real case.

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
