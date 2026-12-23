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
// listener of the failure cancels it.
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
		Shown  any      `json:"shown"`
		Kept   any      `json:"kept"`
		Toasts []toast  `json:"toasts"`
		Heard  *failure `json:"heard"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err, string(out))
	}

	if got.Shown != nil || got.Kept != nil {
		t.Errorf("a refused call answers null, got %v and %v", got.Shown, got.Kept)
	}

	wantToasts := []toast{{Level: "error", Title: "ListPets failed", Message: "The pet is taken.", Tag: "ListPets", Persistent: true}}
	if !reflect.DeepEqual(got.Toasts, wantToasts) {
		t.Errorf("toasts: got %+v, want %+v", got.Toasts, wantToasts)
	}

	wantHeard := &failure{OperationID: "ListPets", Status: 409, Title: "ListPets failed", Message: "The pet is taken."}
	if !reflect.DeepEqual(got.Heard, wantHeard) {
		t.Errorf("the listener heard %+v, want %+v", got.Heard, wantHeard)
	}
}

// TestAPIJS_Timeout runs the generated client in node: a read that times out is asked once more at once, and only a
// second timeout is shown.
func TestAPIJS_Timeout(t *testing.T) {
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

	out, err := exec.CommandContext(t.Context(), node, filepath.Join("testdata", "timeout.js"), api).Output()
	if err != nil {
		t.Fatal(err, string(out))
	}

	var got struct {
		Once       []map[string]any `json:"once"`
		OnceCalls  int              `json:"onceCalls"`
		OnceToasts int              `json:"onceToasts"`
		Twice      any              `json:"twice"`
		TwiceCalls int              `json:"twiceCalls"`
		Toasts     []struct {
			Title   string `json:"title"`
			Message string `json:"message"`
		} `json:"toasts"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err, string(out))
	}

	if len(got.Once) != 1 || got.OnceCalls != 2 || got.OnceToasts != 0 {
		t.Errorf("timed out once: %v after %d calls, %d toasts; want the pets after 2 calls, no toast", got.Once, got.OnceCalls, got.OnceToasts)
	}

	if got.Twice != nil || got.TwiceCalls != 2 || len(got.Toasts) != 1 || got.Toasts[0].Title != "ListPets failed" {
		t.Errorf("timed out twice: %v after %d calls, toasts %+v; want nothing after 2 calls, and ListPets failed shown", got.Twice, got.TwiceCalls, got.Toasts)
	}
}
