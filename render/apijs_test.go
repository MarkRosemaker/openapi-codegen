package render_test

import (
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MarkRosemaker/openapi-codegen/render"
)

// TestAPIJS_Failure runs the generated client in node: a refused call is shown with the problem's detail, unless a
// listener of the failure cancels it; a refused write, a change not saved, in a dialog where the page has one.
func TestAPIJS_Failure(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("api.js runs in node here, which is not installed:", err)
	}

	files, err := render.Files(buildPetDoc(t), genAll)
	if err != nil {
		t.Fatal(err)
	}

	api := filepath.Join(t.TempDir(), "api.js")

	for _, f := range files {
		if f.Name == "api.js" {
			if err := os.WriteFile(api, f.Content, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	out, err := exec.CommandContext(t.Context(), node, filepath.Join("testdata", "failure.js"), api).Output()
	if err != nil {
		t.Fatal(err, string(out))
	}

	type failure struct {
		OperationID string `json:"operationId"`
		Method      string `json:"method"`
		Status      int    `json:"status"`
		Title       string `json:"title"`
		Message     string `json:"message"`
	}

	type toast struct {
		Level      string `json:"level"`
		Title      string `json:"title"`
		Message    string `json:"message"`
		Tag        string `json:"tag"`
		Persistent bool   `json:"persistent"`
	}

	var got struct {
		Shown   any      `json:"shown"`
		Written any      `json:"written"`
		Kept    any      `json:"kept"`
		Toasts  []toast  `json:"toasts"`
		Dialogs []toast  `json:"dialogs"`
		Heard   *failure `json:"heard"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err, string(out))
	}

	if got.Shown != nil || got.Written != nil || got.Kept != nil {
		t.Errorf("a refused call answers null, got %v, %v and %v", got.Shown, got.Written, got.Kept)
	}

	wantToasts := []toast{
		{Level: "error", Title: "ListPets failed", Message: "The pet is taken.", Tag: "ListPets", Persistent: true},
		{Level: "error", Title: "DeletePet failed", Message: "The pet is taken.", Tag: "DeletePet", Persistent: true},
	}
	if !reflect.DeepEqual(got.Toasts, wantToasts) {
		t.Errorf("toasts: got %+v, want %+v: a read refused, and a write on a page with no dialog", got.Toasts, wantToasts)
	}

	wantDialogs := []toast{{Level: "error", Title: "AddPet failed", Message: "The pet is taken.", Tag: "AddPet", Persistent: true}}
	if !reflect.DeepEqual(got.Dialogs, wantDialogs) {
		t.Errorf("dialogs: got %+v, want %+v: a write refused is a change not saved", got.Dialogs, wantDialogs)
	}

	wantHeard := &failure{OperationID: "ListPets", Method: "GET", Status: 409, Title: "ListPets failed", Message: "The pet is taken."}
	if !reflect.DeepEqual(got.Heard, wantHeard) {
		t.Errorf("the listener heard %+v, want %+v", got.Heard, wantHeard)
	}
}
