// This file is written by hand, not by the generator.
//
// It pins that a tuple says of a body that is not JSON what is wrong with it, as every other type does, and the
// generated tests of an operation answering a tuple expect, not that its value is of the wrong kind.

package golden

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"testing"
)

func TestPair_invalid(t *testing.T) {
	t.Parallel()

	var p Pair
	if err := json.Unmarshal([]byte("invalid json"), &p); err == nil {
		t.Error("expected error")
	} else if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
		t.Errorf("got: %T, want: *jsontext.SyntacticError", err)
	}

	if err := json.Unmarshal([]byte(`{"a": 1}`), &p); err == nil {
		t.Error("expected error")
	} else if _, ok := errors.AsType[*json.SemanticError](err); !ok {
		t.Errorf("got: %T, want: *json.SemanticError", err)
	}
}
