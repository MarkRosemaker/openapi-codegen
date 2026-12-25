// Package golden checks a generator's output against the files it is expected to write, kept in a golden directory.
package golden

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/spf13/afero"
)

// Option configures [Compare].
type Option func(*config)

type config struct{ skip func(path string) bool }

// Skip leaves out of the comparison each file of the golden directory skip reports, such as a test written by hand
// beside the generated files, or a file an operating system leaves there.
func Skip(skip func(path string) bool) Option { return func(c *config) { c.skip = skip } }

// Compare reports through tb each file of want, the golden directory, that got, the generated one, does not hold
// alike, and each file got holds that want does not. Both are walked from ".", the root of any afero filesystem.
func Compare(tb testing.TB, want, got afero.Fs, opts ...Option) {
	tb.Helper()

	cfg := config{skip: func(string) bool { return false }}
	for _, opt := range opts {
		opt(&cfg)
	}

	for _, path := range files(tb, want) {
		if cfg.skip(path) {
			continue
		}

		w, err := afero.ReadFile(want, path)
		if err != nil {
			tb.Fatal(err)
		}

		g, err := afero.ReadFile(got, path)
		if err != nil {
			tb.Errorf("%s: not generated: %v", path, err)
			continue
		}

		Bytes(tb, path, w, g)
	}

	for _, path := range files(tb, got) {
		if ok, err := afero.Exists(want, path); err != nil {
			tb.Fatal(err)
		} else if !ok {
			tb.Errorf("%s: generated, but not in the golden directory", path)
		}
	}
}

// files are the paths of the files of fsys, walked from ".", in lexical order. They are collected before any is
// reported, so that a report names the test's line, not one of the walk's.
func files(tb testing.TB, fsys afero.Fs) []string {
	tb.Helper()

	var paths []string

	if err := afero.Walk(fsys, ".", func(path string, info fs.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			paths = append(paths, path)
		}

		return err
	}); err != nil {
		tb.Fatal(err)
	}

	return paths
}

// Bytes reports through tb where got, the generated content of the file path, first differs from want: the line, as
// each holds it.
func Bytes(tb testing.TB, path string, want, got []byte) {
	tb.Helper()

	if bytes.Equal(want, got) {
		return
	}

	w, g := strings.Split(string(want), "\n"), strings.Split(string(got), "\n")

	i := 0
	for i < len(w) && i < len(g) && w[i] == g[i] {
		i++
	}

	line := func(lines []string) string {
		if i < len(lines) {
			return lines[i]
		}

		return "(end of file)"
	}

	tb.Errorf("%s:%d differs\nwant: %s\n got: %s", path, i+1, line(w), line(g))
}

// WriteJSON writes v to the file path of fsys as JSON, one member to a line, to compare as a generated file is: by a
// MarshalWrite method of v's own where it has one, as a list of recorded interactions does, else by encoding/json/v2,
// the members of a map sorted, so that the same value compares the same.
func WriteJSON(tb testing.TB, fsys afero.Fs, path string, v any) {
	tb.Helper()

	f, err := fsys.Create(path)
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()

	if m, ok := v.(interface{ MarshalWrite(io.Writer) error }); ok {
		err = m.MarshalWrite(f)
	} else {
		err = json.MarshalWrite(f, v, jsontext.Multiline(true), json.Deterministic(true))
	}

	if err != nil {
		tb.Fatal(fmt.Errorf("writing %s: %w", path, err))
	}
}
