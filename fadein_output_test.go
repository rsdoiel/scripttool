package scripttool

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/osf"
)

// osfType is the document type FadeIn requires; it refuses type="".
const osfType = "Open Screenplay Format document"

// checkOSF parses an OSF document and fails unless it has FadeIn's document
// type and at least one paragraph containing want.
func checkOSF(t *testing.T, label string, src []byte, want string) {
	t.Helper()
	doc, err := osf.Parse(src)
	if err != nil {
		t.Fatalf("%s: %s", label, err)
	}
	if doc.Type != osfType {
		t.Errorf("%s: document type %q, expected %q", label, doc.Type, osfType)
	}
	if doc.Paragraphs == nil || len(doc.Paragraphs.Para) == 0 {
		t.Fatalf("%s: no paragraphs in:\n%s", label, src)
	}
	if !strings.Contains(strings.ToUpper(string(src)), want) {
		t.Errorf("%s: %q not in the output", label, want)
	}
}

// readFadeIn opens a FadeIn file and returns its document.xml, failing
// unless that is the archive's only entry.
func readFadeIn(t *testing.T, fName string) []byte {
	t.Helper()
	r, err := zip.OpenReader(fName)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != "document.xml" {
		names := []string{}
		for _, f := range r.File {
			names = append(names, f.Name)
		}
		t.Fatalf("%s: expected one entry document.xml, got %v", fName, names)
	}
	rc, err := r.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	src, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// TestFdxToOSF: fdx2osf writes the screenplay, not an empty document.
func TestFdxToOSF(t *testing.T) {
	in, err := os.Open(filepath.Join("testdata", "sample-01.fdx"))
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out := new(bytes.Buffer)
	if err := FdxToOSF(in, out); err != nil {
		t.Fatal(err)
	}
	checkOSF(t, "fdx2osf", out.Bytes(), "LIBRARY")
}

// TestFadeInWriters: fdx2fadein, fountain2fadein and osf2fadein write a zip
// with one document.xml that FadeIn accepts and fadein2fountain reads back.
func TestFadeInWriters(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		verb, input string
		run         func(io.Reader, string) error
	}{
		{"fdx2fadein", "sample-01.fdx", FdxToFadeIn},
		{"fountain2fadein", "sample-01.fountain", FountainToFadeIn},
		{"osf2fadein", "sample-01.osf", OSFToFadeIn},
	} {
		in, err := os.Open(filepath.Join("testdata", c.input))
		if err != nil {
			t.Fatal(err)
		}
		outName := filepath.Join(dir, c.verb+".fadein")
		err = c.run(in, outName)
		in.Close()
		if err != nil {
			t.Fatalf("%s: %s", c.verb, err)
		}
		checkOSF(t, c.verb, readFadeIn(t, outName), "LIBRARY")

		back := new(bytes.Buffer)
		if err := FadeInToFountain(outName, back); err != nil {
			t.Fatalf("%s, read back: %s", c.verb, err)
		}
		if !strings.Contains(back.String(), "LIBRARY") {
			t.Errorf("%s, read back: scene heading missing from:\n%s", c.verb, back.String())
		}
	}
}
