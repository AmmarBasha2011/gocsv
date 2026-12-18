package gocsv

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

type marshalFileRow struct {
	Name string `csv:"name"`
}

// TestMarshalFileDropsLeftoverContent covers writing a shorter data set over a
// file that already holds a longer one: the bytes past the new end must go.
func TestMarshalFileDropsLeftoverContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	long := []marshalFileRow{{Name: "first"}, {Name: "second"}}
	short := []marshalFileRow{{Name: "only"}}

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := MarshalFile(&long, f); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	f, err = os.OpenFile(path, os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := MarshalFile(&short, f); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "name\nonly\n"; string(got) != want {
		t.Errorf("file after rewriting: got %q, want %q", got, want)
	}
}

// TestMarshalFileKeepsAppendedContent covers a file opened for appending: the
// bytes written before the call must survive.
func TestMarshalFileKeepsAppendedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, name := range []string{"one", "two"} {
		rows := []marshalFileRow{{Name: name}}
		if err := MarshalFile(&rows, f); err != nil {
			t.Fatal(err)
		}
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "name\none\nname\ntwo\n"; string(got) != want {
		t.Errorf("appended file: got %q, want %q", got, want)
	}
}

// TestMarshalFileToPipe covers a destination that has no end to cut at.
func TestMarshalFileToPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	rows := []marshalFileRow{{Name: "one"}}
	if err := MarshalFile(&rows, w); err != nil {
		t.Fatalf("writing to a pipe: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if want := "name\none\n"; string(got) != want {
		t.Errorf("pipe content: got %q, want %q", got, want)
	}
}
