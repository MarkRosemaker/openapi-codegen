package ir

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"github.com/MarkRosemaker/openapi"
)

// ExtensionIgnoreUnknown is the document extension that, where true, makes the client ignore the members of a
// response the specification does not know, unless it is in debug mode, which records them.
const ExtensionIgnoreUnknown = "x-ignore-unknown-members"

// rootFlag reports whether the document extension name is set to true. Anything but a boolean is an error.
func rootFlag(doc *openapi.Document, name string) (bool, error) {
	if len(doc.Extensions) == 0 {
		return false, nil
	}

	var ext map[string]any
	if err := json.Unmarshal(doc.Extensions, &ext); err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}

	v, ok := ext[name]
	if !ok {
		return false, nil
	}

	on, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("%s: must be true or false", name)
	}

	return on, nil
}

// DecodeOpts is the Go expression of the options the client decodes a response with.
func (doc Document) DecodeOpts() string {
	switch {
	case !doc.IgnoreUnknown:
		return "jsonOpts"
	case doc.Debug:
		return "c.decodeOpts()"
	default:
		return "jsonOptsLenient"
	}
}

// VariantMembers is the Go literal of the members an alternative of a union declares, nil where it may hold others.
func (doc Document) VariantMembers(v UnionVariant) string {
	members, ok := doc.variantMembers(v)
	if !ok {
		return "nil"
	}

	var b strings.Builder

	b.WriteString("map[string]bool{")

	for _, m := range members {
		fmt.Fprintf(&b, "%q: true, ", m)
	}

	return strings.TrimSuffix(b.String(), ", ") + "}"
}

// variantMembers are the members an alternative declares, those of any of its own alternatives where it is a union
// too; ok is false where it may hold others.
func (doc Document) variantMembers(v UnionVariant) (members []string, ok bool) {
	if v.Object {
		return v.Members, true
	}

	i := slices.IndexFunc(doc.Schemas, func(s Schema) bool { return s.Name == v.Type && s.Kind == SchemaKindUnion })
	if i < 0 {
		return nil, false
	}

	for _, nested := range doc.Schemas[i].UnionVariants {
		m, ok := doc.variantMembers(nested)
		if !ok {
			return nil, false
		}

		members = append(members, m...)
	}

	slices.Sort(members)

	return slices.Compact(members), true
}
