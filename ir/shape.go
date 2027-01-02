package ir

import (
	"slices"

	"github.com/MarkRosemaker/openapi"
	edit "github.com/MarkRosemaker/openapi-edit"
)

// readShapes gives each schema of doc the type its keywords say it has, where the type it declares, or the lack of
// one, would lose them: a union that also says it is an object is the union alone, as its alternatives say the rest,
// and properties without a type are those of an object.
func readShapes(doc *openapi.Document) {
	edit.WalkSchemas(doc, func(s *openapi.Schema) {
		switch {
		case s.Ref != nil || len(s.AllOf) > 0:
		case len(s.OneOf) == 0 && len(s.AnyOf) == 0:
			if s.Type == "" && len(s.Properties) > 0 {
				s.Type = openapi.TypeObject
			}
		case s.Type == openapi.TypeObject && len(s.Properties) == 0 && s.AdditionalProperties == nil &&
			!slices.ContainsFunc(slices.Concat(s.OneOf, s.AnyOf), isOnlyConstraint):
			s.Type = ""
		}
	})
}

// isOnlyConstraint reports whether s, an alternative, says nothing of what it holds but, say, which members of the
// schema beside it are required.
func isOnlyConstraint(s *openapi.Schema) bool { return isOpen(deref(s)) }
